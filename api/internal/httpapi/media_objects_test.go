package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"vaghty.com/barbers/internal/media"
)

func TestMinIOMediaMigrationAndVideo(t *testing.T) {
	objects, _, err := media.ObjectsFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if objects == nil {
		t.Skip("isolated MinIO bucket required")
	}
	f := newProviderOwnershipFixture(t, objects)
	owner, stranger := &f.owners[0], &f.owners[1]

	var rawPNG bytes.Buffer
	if err = png.Encode(&rawPNG, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	legacy := media.Store{DB: f.db}
	raw, err := legacy.Upload(f.ctx, owner.session.Principal, "test-legacy-"+owner.workspace.ID, rawPNG.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var asset media.Asset
	if err = json.Unmarshal(raw.Body, &asset); err != nil {
		t.Fatal(err)
	}
	post := f.createContent(t, owner, asset, "post", "migrated photo")
	path := "/v1/public/media/" + asset.ID
	f.setPublished(t, owner, true)
	before, _ := f.request(t, nil, http.MethodGet, path, nil, 0)
	if before.Code != http.StatusOK || before.Body.Len() == 0 {
		t.Fatalf("legacy public image failed: %d", before.Code)
	}

	store := media.Store{DB: f.db, Objects: objects, WriteObjects: true}
	if copied, err := store.CopyLegacy(f.ctx); err != nil || copied < 1 {
		t.Fatalf("copy: %d, %v", copied, err)
	}
	if copied, err := store.CopyLegacy(f.ctx); err != nil || copied != 0 {
		t.Fatalf("copy repeated: %d, %v", copied, err)
	}
	if pruned, err := store.PruneLegacy(f.ctx); err != nil || pruned < 1 {
		t.Fatalf("prune: %d, %v", pruned, err)
	}
	after, _ := f.request(t, nil, http.MethodGet, path, nil, 0)
	if after.Code != http.StatusOK || !bytes.Equal(after.Body.Bytes(), before.Body.Bytes()) {
		t.Fatalf("public image changed after prune: %d", after.Code)
	}
	denied, _ := f.request(t, stranger, http.MethodGet, "/v1/provider/media/"+asset.ID, nil, 0)
	assertSecurityFailure(t, denied, http.StatusNotFound, "media.not_found")
	archived, _ := f.request(t, owner, http.MethodPatch, "/v1/provider/content/"+post.ID, media.Edit{Archived: true}, post.Version)
	if archived.Code != http.StatusOK {
		t.Fatalf("archive: %d", archived.Code)
	}
	hidden, _ := f.request(t, nil, http.MethodGet, path, nil, 0)
	assertSecurityFailure(t, hidden, http.StatusNotFound, "media.not_found")

	video, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=64x64:r=15:d=1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-f", "mp4", "-movflags", "frag_keyframe+empty_moov", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	var upload bytes.Buffer
	multipartWriter := multipart.NewWriter(&upload)
	part, err := multipartWriter.CreateFormFile("file", "fixture.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(video); err != nil {
		t.Fatal(err)
	}
	if err = multipartWriter.Close(); err != nil {
		t.Fatal(err)
	}
	uploaded, _ := f.rawRequest(t, owner, http.MethodPost, "/v1/provider/media", upload.Bytes(), multipartWriter.FormDataContentType(), 0)
	clip := ownershipJSON[media.Asset](t, uploaded)
	if clip.MIME != "video/mp4" || clip.Width != 64 || clip.Height != 64 {
		t.Fatalf("unexpected clip metadata: %+v", clip)
	}
	var key, checksum string
	var data []byte
	if err = f.db.QueryRow(f.ctx, "SELECT object_key,object_sha256,data FROM shop_media WHERE id=$1", clip.ID).Scan(&key, &checksum, &data); err != nil || data != nil {
		t.Fatalf("object-only upload: %v", err)
	}
	avatar, _ := f.request(t, owner, http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": clip.ID}, 1)
	assertSecurityFailure(t, avatar, http.StatusBadRequest, "media.avatar_image_required")
	story := f.createContent(t, owner, clip, "story", "synthetic video")
	full, _ := f.request(t, nil, http.MethodGet, "/v1/public/media/"+clip.ID, nil, 0)
	sum := sha256.Sum256(full.Body.Bytes())
	if full.Code != http.StatusOK || hex.EncodeToString(sum[:]) != checksum ||
		full.Header().Get("Content-Type") != "video/mp4" || !bytes.Contains(full.Body.Bytes(), []byte("moov")) {
		t.Fatalf("invalid public MP4: status %d, size %d", full.Code, full.Body.Len())
	}

	for _, tc := range []struct {
		value string
		code  int
		start int
		end   int
	}{
		{"bytes=0-0", 206, 0, 1},
		{"bytes=5-25", 206, 5, 26},
		{"bytes=-8", 206, full.Body.Len() - 8, full.Body.Len()},
		{"bytes=999999-", 416, 0, 0},
	} {
		req := httptest.NewRequest(http.MethodGet, securityOrigin+"/v1/public/media/"+clip.ID, nil)
		req.Header.Set("Range", tc.value)
		response := httptest.NewRecorder()
		f.handler.ServeHTTP(response, req)
		if response.Code != tc.code || !bytes.Equal(response.Body.Bytes(), full.Body.Bytes()[tc.start:tc.end]) {
			t.Fatalf("range %s: %d, %d bytes", tc.value, response.Code, response.Body.Len())
		}
	}
	head, _ := f.request(t, nil, http.MethodHead, "/v1/public/media/"+clip.ID, nil, 0)
	if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Length") != fmt.Sprint(full.Body.Len()) {
		t.Fatalf("bad HEAD: %d, %v", head.Code, head.Header())
	}
	if _, err = f.db.Exec(f.ctx, "UPDATE shop_content SET expires_at=clock_timestamp()-interval '1 hour' WHERE id=$1", story.ID); err != nil {
		t.Fatal(err)
	}
	expired, _ := f.request(t, nil, http.MethodGet, "/v1/public/media/"+clip.ID, nil, 0)
	assertSecurityFailure(t, expired, http.StatusNotFound, "media.not_found")

	var archive bytes.Buffer
	if err = store.Export(f.ctx, &archive); err != nil {
		t.Fatal(err)
	}
	if count, err := objects.Import(f.ctx, &archive); err != nil || count < 2 {
		t.Fatalf("archive round trip: %d, %v", count, err)
	}
	inventory, err := store.Verify(f.ctx)
	if err != nil || inventory.Files < 2 || inventory.ObjectOnly != inventory.Files || inventory.LegacyBytes != 0 {
		t.Fatalf("final media inventory: %+v, %v", inventory, err)
	}
}
