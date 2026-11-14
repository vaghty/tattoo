package httpapi

import (
 "net/http"
 "vaghty.com/barbers/internal/shop"
)

func(a Auth) RegisterPrivateBookingDetails(mux *http.ServeMux){
 for _,realm:=range []string{"customer","provider"}{
  for _,suffix:=range []string{"details","calendar.ics"}{
   mux.Handle("GET /v1/"+realm+"/bookings/{id}/"+suffix,Origin(a.Origin,http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    w.Header().Set("Cache-Control","no-store")
    session,e:=a.Service.Authenticate(r.Context(),realm,cookie(r,realm+"_session"));if e!=nil{a.fail(w,r,e);return}
    detail,e:=a.Shop.BookingDetails(r.Context(),realm,session.Principal,r.PathValue("id"));if e!=nil{shopFail(w,r,e);return}
    detail.Delivery=shop.BookingDeliveryCapabilities{SMSEnabled:a.Notices!=nil&&a.Notices.Enabled,SMSRecoveryEnabled:a.Notices!=nil&&a.Notices.Transport.Key!="",PushEnabled:a.Push!=nil}
    if suffix=="calendar.ics"{
     if detail.Status=="held"||detail.Status=="pending" {shopFail(w,r,shop.ErrConflict);return}
     w.Header().Set("Content-Type","text/calendar; charset=utf-8")
     w.Header().Set("Content-Disposition",`attachment; filename="vaghty-booking.ics"`)
     w.Header().Set("X-Content-Type-Options","nosniff")
     _,_=w.Write([]byte(detail.CalendarICS()));return
    }
    JSON(w,http.StatusOK,detail)
   })))
  }
 }
}
