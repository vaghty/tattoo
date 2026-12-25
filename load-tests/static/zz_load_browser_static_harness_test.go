package main

import (
 "context"
 "encoding/json"
 "fmt"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Real static route handler only. Allow only files in the exact local export
// and four public shell pages; never mount or forward any API/auth route.
func TestLocalBrowserStaticOnlyHarness(t *testing.T) {
 dir:=os.Getenv("LOAD_STATIC_DIR");ready:=os.Getenv("LOAD_READY_FILE");stop:=os.Getenv("LOAD_STOP_FILE")
 if dir==""||ready==""||stop=="" {t.Fatal("missing explicit local fixture configuration")}
 files:=map[string]bool{}
 err:=filepath.WalkDir(dir,func(p string,d os.DirEntry,e error)error{
  if e!=nil{return e};if d.IsDir(){return nil};if d.Type()&os.ModeSymlink!=0{return fmt.Errorf("symlink not allowed: %s",p)};rel,err:=filepath.Rel(dir,p);if err!=nil{return err};files["/"+filepath.ToSlash(rel)]=true;return nil})
 if err!=nil{t.Fatal(err)}
 pages:=map[string]bool{"/landing/":true,"/help/":true,"/privacy/":true,"/terms/":true}
 listener,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil {t.Fatal(err)}
 app:=routesWithBudget(func(context.Context) readinessStatus{return readinessStatus{}},dir,64,128)
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if _,err:=os.Stat(stop);err==nil{http.Error(w,"operator stop",503);return}
  if r.Method!="GET"&&r.Method!="HEAD" {http.Error(w,"method not allowed",405);return}
  if strings.HasPrefix(r.URL.Path,"/v1/") || r.URL.RawQuery!="" {http.NotFound(w,r);return}
  if !pages[r.URL.Path]&&!files[r.URL.Path]{http.NotFound(w,r);return}
  app.ServeHTTP(w,r)
 })
 srv:=&http.Server{Handler:handler,ReadHeaderTimeout:2*time.Second,ReadTimeout:4*time.Second,WriteTimeout:5*time.Second,IdleTimeout:15*time.Second}
 done:=make(chan error,1);go func(){done<-srv.Serve(listener)}()
 b,_:=json.Marshal(map[string]string{"base":"http://"+listener.Addr().String(),"scope":"static-browser-only"})
 if err:=os.WriteFile(ready,b,0600);err!=nil{t.Fatal(err)}
 deadline:=time.After(5*time.Minute);ticker:=time.NewTicker(250*time.Millisecond);defer ticker.Stop()
 for {select {case <-ticker.C:if _,err:=os.Stat(stop);err==nil{ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);_ = srv.Shutdown(ctx);cancel();return}
 case <-deadline:_=srv.Close();t.Fatal("local fixture lifetime exceeded")
 case err:=<-done:if err!=http.ErrServerClosed{t.Fatal(err)};return}}
}
