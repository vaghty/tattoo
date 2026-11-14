// Disposable probes: inject into a temporary API copy; never the checkout.
package main
import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "log/slog"
 "math"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "sort"
 "sync"
 "sync/atomic"
 "testing"
 "time"
 "github.com/jackc/pgx/v5/pgxpool"
 "vaghty.com/barbers/internal/httpapi"
 "vaghty.com/barbers/internal/identity"
 "vaghty.com/barbers/internal/publicsite"
 "vaghty.com/barbers/internal/shop"
 "vaghty.com/barbers/internal/sms"
 "vaghty.com/barbers/migrations"
)
func auditFixture(t *testing.T) (context.Context,*pgxpool.Pool,*identity.Service) {
 t.Helper(); dsn:=os.Getenv("TEST_DATABASE_URL"); if dsn=="" { t.Skip("TEST_DATABASE_URL required") }
 u,e:=url.Parse(dsn); if e!=nil || u.Path!="/barbers_test" || (u.Hostname()!="localhost" && !net.ParseIP(u.Hostname()).IsLoopback()) { t.Fatal("audit requires loopback barbers_test") }
 t.Setenv("DB_POOL_MAX_CONNS","16"); cfg,e:=databaseConfig(dsn,true); if e!=nil { t.Fatal(e) }
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute); t.Cleanup(cancel)
 db,e:=pgxpool.NewWithConfig(ctx,cfg); if e!=nil { t.Fatal(e) }; t.Cleanup(db.Close)
 if e=migrations.Apply(ctx,db); e!=nil { t.Fatal(e) }
 id,e:=identity.New(db,bytes.Repeat([]byte{251},32),sms.TestSender{}); if e!=nil { t.Fatal(e) }; id.UseTestCode("123456")
 previous:=slog.Default(); slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard,nil))); t.Cleanup(func(){slog.SetDefault(previous)})
 return ctx,db,id
}
func auditLogin(t *testing.T,ctx context.Context,id *identity.Service,realm string) identity.Session {
 t.Helper(); phone:=fmt.Sprintf("+989%09d",time.Now().UnixNano()%1000000000)
 c,e:=id.Request(ctx,realm,phone,identity.NewID("auditip")); if e!=nil { t.Fatal(e) }
 s,e:=id.Verify(ctx,realm,c.ID,"123456"); if e!=nil { t.Fatal(e) }; return s
}
func TestAuditProviderProfileBoundedLoad(t *testing.T) {
 ctx,db,id:=auditFixture(t); session:=auditLogin(t,ctx,id,"provider")
 a:=&httpapi.Auth{Service:id,Origin:"https://audit.example.test",Secure:true}
 h:=httpapi.Budget(routes(func(context.Context)error{return nil},t.TempDir(),a),64,128)
 request:=func()(int,time.Duration){
  r:=httptest.NewRequest("GET","https://audit.example.test/v1/provider/profile",nil).WithContext(ctx)
  r.AddCookie(&http.Cookie{Name:"provider_session",Value:session.Access}); w:=httptest.NewRecorder(); start:=time.Now(); h.ServeHTTP(w,r); elapsed:=time.Since(start)
  if w.Code==200 { var p identity.Profile; if e:=json.Unmarshal(w.Body.Bytes(),&p); e!=nil || p.ID=="" || p.Realm!="provider" { return 599,elapsed } }; return w.Code,elapsed
 }
 for i:=0;i<10;i++ { code,_:=request(); if code!=200 {t.Fatalf("warmup status%d",code)} }
 pct:=func(v []float64,p float64)float64 {if len(v)==0{return 0};sort.Float64s(v);i:=int(math.Ceil(float64(len(v))*p))-1;return v[max(0,min(i,len(v)-1))]}
 for _,concurrency:=range []int{1,8,32,80}{
  const total=200;var next atomic.Int64;var wg sync.WaitGroup;var mu sync.Mutex
  statuses:=map[int]int{};all:=make([]float64,0,total);good:=make([]float64,0,total);gate:=make(chan struct{});before:=db.Stat()
  for worker:=0;worker<concurrency;worker++ {wg.Add(1);go func(){defer wg.Done();<-gate;for {if next.Add(1)>total{return};code,elapsed:=request();mu.Lock();statuses[code]++;ms:=float64(elapsed)/float64(time.Millisecond);all=append(all,ms);if code==200{good=append(good,ms)};mu.Unlock()}}()}
  start:=time.Now();close(gate);wg.Wait();elapsed:=time.Since(start);after:=db.Stat();recovery:=map[int]int{};var recoveryMax time.Duration
  for i:=0;i<10;i++{code,latency:=request();recovery[code]++;recoveryMax=max(recoveryMax,latency)}
  report:=map[string]any{"scope":"in-process httptest; isolated Postgres; synthetic provider; JSON logs discarded; excludes proxy/TLS/network/Redis/vendors/workers","concurrency":concurrency,"requests":total,"budget":64,"pool_max":16,"elapsed_ms":float64(elapsed)/float64(time.Millisecond),"throughput_rps":float64(total)/elapsed.Seconds(),"statuses":statuses,"p50_ms":pct(all,.50),"p95_ms":pct(all,.95),"p99_ms":pct(all,.99),"success_p95_ms":pct(good,.95),"recovery_statuses":recovery,"recovery_max_ms":float64(recoveryMax)/float64(time.Millisecond),"db_acquires":after.AcquireCount()-before.AcquireCount(),"db_empty_acquires":after.EmptyAcquireCount()-before.EmptyAcquireCount(),"db_acquire_duration_ms":float64(after.AcquireDuration()-before.AcquireDuration())/float64(time.Millisecond)}
  raw,e:=json.Marshal(report);if e!=nil{t.Fatal(e)};t.Logf("AUDIT_LOAD %s",raw)
  if recovery[200]!=10{t.Errorf("recovery failed at%d: %v",concurrency,recovery)};for code:=range statuses{if code!=200&&code!=503{t.Errorf("unexpected status%d at%d",code,concurrency)}}
 }
}
func TestAuditTenantCheckoutRejectsMixedUsernameAndQuote(t *testing.T){
 ctx,db,id:=auditFixture(t);ownerA,ownerB:=auditLogin(t,ctx,id,"provider"),auditLogin(t,ctx,id,"provider");customer:=auditLogin(t,ctx,id,"customer")
 if e:=id.Update(ctx,customer,"Audit synthetic customer",1);e!=nil{t.Fatal(e)};store:=&shop.Store{DB:db,Identity:id}
 create:=func(owner identity.Session)shop.Workspace{
  d:=shop.Document{Name:"Audit synthetic shop",OwnerName:"Audit owner",Address:"Audit address",Neighborhood:"Audit district",Services:[]shop.Service{{Name:"Synthetic service",Price:"1000000",Duration:30,Deposit:0}},Week:[]shop.Day{},Exceptions:[]shop.Exception{}}
  for day:=0;day<7;day++{d.Week=append(d.Week,shop.Day{Day:day,Intervals:[]shop.Interval{{Start:"08:00",End:"20:00"}}})}
  out,e:=store.Save(ctx,owner.Principal,identity.NewID("auditkey"),1,shop.Save{Document:d,Published:true});if e!=nil{t.Fatal(e)};var w shop.Workspace;if e=json.Unmarshal(out.Body,&w);e!=nil{t.Fatal(e)};return w
 }
 a,b:=create(ownerA),create(ownerB);sites,e:=publicsite.New("https://audit.test","audit.test");if e!=nil{t.Fatal(e)}
 auth:=&httpapi.Auth{Service:id,Shop:store,Origin:sites.Origin,Secure:true,Sites:sites};h:=httpapi.Budget(routes(func(context.Context)error{return nil},t.TempDir(),auth),64,128)
 request:=func(host,path string,body any,authenticated bool)*httptest.ResponseRecorder{
  raw,e:=json.Marshal(body);if e!=nil{t.Fatal(e)};r:=httptest.NewRequest("POST","https://"+host+path,bytes.NewReader(raw)).WithContext(ctx);r.Header.Set("Origin","https://"+host);r.Header.Set("Content-Type","application/json");r.Header.Set("Idempotency-Key",identity.NewID("auditkey"))
  if authenticated{r.AddCookie(&http.Cookie{Name:"customer_session",Value:customer.Access});r.Header.Set("X-CSRF-Token",customer.CSRF)};w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 selection:=shop.QuoteInput{ServiceIDs:[]string{b.Document.Services[0].ID},Date:time.Now().In(shop.Tehran).AddDate(0,0,1).Format("2006-01-02"),Start:"10:00"}
 quoted:=request(b.Username+".audit.test","/v1/public/businesses/"+b.Username+"/quote",selection,false);if quoted.Code!=200{t.Fatalf("quote status%d",quoted.Code)};var quote shop.BookingQuote;if e=json.Unmarshal(quoted.Body.Bytes(),&quote);e!=nil{t.Fatal(e)}
 response:=request(a.Username+".audit.test","/v1/customer/bookings",shop.CheckoutInput{Username:a.Username,Quote:selection,QuoteToken:quote.Token},true)
 if response.Code==200{var booking shop.CustomerBooking;if e=json.Unmarshal(response.Body.Bytes(),&booking);e!=nil{t.Fatal(e)};var actual string;if e=db.QueryRow(ctx,`SELECT business_id FROM appointments WHERE id=$1 AND customer_id=$2`,booking.ID,customer.Principal).Scan(&actual);e!=nil{t.Fatal(e)};t.Logf("AUDIT_TENANT_MISMATCH status=%d created_in_quote_business=%v host_business_was_quote_business=%v",response.Code,actual==b.ID,a.ID==b.ID)}
 if response.Code!=404{t.Fatalf("tenant A accepted B quote: HTTP%d; expected404; credentials and private data omitted",response.Code)}
 var count int;if e=db.QueryRow(ctx,`SELECT count(*) FROM appointments WHERE business_id=$1 AND customer_id=$2`,b.ID,customer.Principal).Scan(&count);e!=nil{t.Fatal(e)};if count!=0{t.Fatalf("foreign booking count%d",count)}
}
