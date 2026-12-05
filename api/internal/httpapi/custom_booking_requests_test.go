package httpapi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

func TestCustomBookingHTTPPrivateAttachments(t *testing.T) {
	f := newSecurityFixture(t)
	request := func(realm, method, path, contentType string, payload io.Reader, version int64, ranged bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, payload).WithContext(f.ctx)
		if session, ok := f.sessions[realm]; ok {
			req.AddCookie(&http.Cookie{Name: realm + "_session", Value: session.Access})
			req.Header.Set("X-CSRF-Token", session.CSRF)
		}
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Origin", securityOrigin)
		req.Header.Set("Idempotency-Key", identity.NewID("key"))
		if version > 0 {
			req.Header.Set("If-Match", strconv.Quote(strconv.FormatInt(version, 10)))
		}
		if ranged {
			req.Header.Set("Range", "bytes=0-7")
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, req)
		return w
	}
	response := request("customer", "PATCH", "/v1/customer/profile", "application/json", bytes.NewBufferString(`{"name":"مشتری آزمون"}`), f.profiles["customer"].Version, false)
	if response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	doc := shop.Document{Name: "آرایشگاه نمونه", OwnerName: "آراد", Address: "خیابان آزمون پلاک یک", Neighborhood: "محله آزمون", Services: []shop.Service{{Name: "کوتاهی", Price: "2500000", Duration: 30}}, Week: []shop.Day{{Day: 1, Intervals: []shop.Interval{{Start: "09:00", End: "12:00"}}}}, Exceptions: []shop.Exception{}}
	encoded, _ := json.Marshal(shop.Save{Document: doc, Published: true})
	response = request("provider", "POST", "/v1/provider/workspace", "application/json", bytes.NewReader(encoded), 1, false)
	var business shop.Workspace
	if e := json.Unmarshal(response.Body.Bytes(), &business); e != nil || response.Code != 200 || business.Username == "" {
		t.Fatal(response.Code, response.Body.String(), e)
	}
	post := func(raw []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		form.WriteField("username", business.Username)
		form.WriteField("note", "توضیحات خصوصی سفارش")
		part, e := form.CreateFormFile("attachment", "sample.png")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = part.Write(raw); e != nil {
			t.Fatal(e)
		}
		if e = form.Close(); e != nil {
			t.Fatal(e)
		}
		return request("customer", "POST", "/v1/customer/booking-requests/custom", form.FormDataContentType(), &body, 0, false)
	}
	response = post([]byte("not an actual image"))
	assertSecurityFailure(t, response, 400, "booking_request.attachment_invalid")
	var sample bytes.Buffer
	if e := png.Encode(&sample, image.NewRGBA(image.Rect(0, 0, 3, 3))); e != nil {
		t.Fatal(e)
	}
	response = post(sample.Bytes())
	var created shop.BookingRequestCommand
	if e := json.Unmarshal(response.Body.Bytes(), &created); e != nil || response.Code != 200 || created.ID == "" {
		t.Fatal(response.Code, response.Body.String(), e)
	}
	path := "/booking-requests/" + created.ID
	response = request("provider", "GET", "/v1/provider"+path, "", nil, 0, false)
	var detail shop.BookingRequest
	if e := json.Unmarshal(response.Body.Bytes(), &detail); e != nil || response.Code != 200 || len(detail.Attachments) != 1 || detail.Note != "توضیحات خصوصی سفارش" {
		t.Fatal(response.Code, response.Body.String(), e)
	}
	file := detail.Attachments[0].ID
	for _, realm := range []string{"provider", "customer"} {
		response = request(realm, "GET", "/v1/"+realm+path+"/attachments/"+file, "", nil, 0, true)
		if response.Code != 206 || response.Header().Get("Content-Type") != "image/png" || response.Header().Get("Cache-Control") != "private, no-store" || !bytes.Equal(response.Body.Bytes(), sample.Bytes()[:8]) {
			t.Fatal(response.Code, response.Header())
		}
	}
	response = request("", "GET", "/v1/customer"+path+"/attachments/"+file, "", nil, 0, false)
	if response.Code != 401 {
		t.Fatal(response.Code)
	}
	response = request("", "GET", "/v1/public/media/"+file, "", nil, 0, false)
	if response.Code != 404 {
		t.Fatal("private media reachable publicly", response.Code)
	}
	if f.gateway.calls.Load() != 0 {
		t.Fatal("intake attempted payment")
	}
}
