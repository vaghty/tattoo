package main

import (
 "context"
 "encoding/json"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Isolated harness: real repository static handler/budget, auth registration
// omitted on purpose. It cannot serve API/DB operations.
func TestLocalStaticOnlyHarness(t *testing.T) {
 dir := os.Getenv("LOAD_STATIC_DIR")
 marker := os.Getenv("LOAD_STATIC_MARKER")
 ready := os.Getenv("LOAD_READY_FILE")
 stop := os.Getenv("LOAD_STOP_FILE")
 if dir == "" || marker == "" || ready == "" || stop == "" { t.Fatal("missing explicit local fixture configuration") }
 if _,err:=os.Stat(filepath.Join(dir,"index.html"));err!=nil {t.Fatal(err)}
 listener,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil {t.Fatal(err)}
 app:=routesWithBudget(func(context.Context) readinessStatus{return readinessStatus{}},dir,64,128)
 allowed:=map[string]bool{"/":true,"/discover/":true,"/provider/":true,"/account/":true,"/booking/":true}
 asset:=os.Getenv("LOAD_ASSET_PATH");if strings.HasPrefix(asset,"/_next/static/")&&strings.HasSuffix(asset,".js"){allowed[asset]=true}else{t.Fatal("invalid static asset path")}
 guard:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"&&r.Method!="HEAD" {http.Error(w,"method not allowed",405);return}
  if r.URL.Path=="/__load_test_identity" {w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(map[string]string{"scope":"static-only","marker":marker});return}
  if _,err:=os.Stat(stop);err==nil{http.Error(w,"operator stop",503);return}
  if !allowed[r.URL.Path] || r.URL.RawQuery!="" {http.NotFound(w,r);return}
  app.ServeHTTP(w,r)
 })
 srv:=&http.Server{Handler:guard,ReadHeaderTimeout:2*time.Second,ReadTimeout:4*time.Second,WriteTimeout:5*time.Second,IdleTimeout:15*time.Second}
 done:=make(chan error,1);go func(){done<-srv.Serve(listener)}()
 b,_:=json.Marshal(map[string]string{"base":"http://"+listener.Addr().String(),"scope":"static-only","marker":marker,"asset":asset})
 if err:=os.WriteFile(ready,b,0600);err!=nil{t.Fatal(err)}
 deadline:=time.After(20*time.Minute)
 ticker:=time.NewTicker(250*time.Millisecond);defer ticker.Stop()
 for {select {
  case <-ticker.C:
   if _,err:=os.Stat(stop);err==nil {ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);_ = srv.Shutdown(ctx);cancel();return}
  case <-deadline:
   _=srv.Close();t.Fatal("local fixture lifetime exceeded")
  case err:=<-done: if err!=http.ErrServerClosed {t.Fatal(err)};return
 }}
}
