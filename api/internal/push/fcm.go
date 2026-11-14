// Package push sends generic authenticated inbox hints; private appointment
// content is always fetched through the participant's normal realm session.
package push

import(
 "context"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "sync"
 "time"
)

var ErrUnavailable=errors.New("push.unavailable")
var ErrInvalidToken=errors.New("push.invalid_token")
type Message struct{Token,Realm,NotificationID,Path string}
type Sender interface{Send(context.Context,Message)error}
type FCM struct{
 Project string
 Email string
 KeyID string
 key *rsa.PrivateKey
 Client *http.Client
 mu sync.Mutex
 token string
 expires time.Time
}
func NewFCM(raw []byte,client *http.Client)(*FCM,error){
 var c struct{Type string `json:"type"`;Project string `json:"project_id"`;Email string `json:"client_email"`;KeyID string `json:"private_key_id"`;Key string `json:"private_key"`;TokenURI string `json:"token_uri"`}
 if len(raw)>65536||json.Unmarshal(raw,&c)!=nil||c.Type!="service_account"||!regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}$`).MatchString(c.Project)||c.Email==""||len(c.Email)>320||len(c.KeyID)>256||(c.TokenURI!=""&&c.TokenURI!="https://oauth2.googleapis.com/token"){return nil,ErrUnavailable}
 block,_:=pem.Decode([]byte(c.Key));if block==nil{return nil,ErrUnavailable}
 parsed,e:=x509.ParsePKCS8PrivateKey(block.Bytes);if e!=nil{return nil,ErrUnavailable}
 key,ok:=parsed.(*rsa.PrivateKey);if !ok||key.N.BitLen()<2048{return nil,ErrUnavailable}
 if e=key.Validate();e!=nil{return nil,ErrUnavailable}
 if client==nil{client=&http.Client{Timeout:10*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 return &FCM{Project:c.Project,Email:c.Email,KeyID:c.KeyID,key:key,Client:client},nil
}
func encode(v any)string{b,_:=json.Marshal(v);return base64.RawURLEncoding.EncodeToString(b)}
func(f *FCM) access(ctx context.Context)(string,error){
 f.mu.Lock();defer f.mu.Unlock()
 if f.token!=""&&time.Until(f.expires)>time.Minute{return f.token,nil}
 now:=time.Now().UTC()
 header:=map[string]string{"alg":"RS256","typ":"JWT"};if f.KeyID!=""{header["kid"]=f.KeyID}
 signed:=encode(header)+"."+encode(map[string]any{"iss":f.Email,"scope":"https://www.googleapis.com/auth/firebase.messaging","aud":"https://oauth2.googleapis.com/token","iat":now.Unix(),"exp":now.Add(time.Hour).Unix()})
 hash:=sha256.Sum256([]byte(signed));signature,e:=rsa.SignPKCS1v15(rand.Reader,f.key,crypto.SHA256,hash[:]);if e!=nil{return "",ErrUnavailable}
 assertion:=signed+"."+base64.RawURLEncoding.EncodeToString(signature)
 form:=url.Values{"grant_type":{"urn:ietf:params:oauth:grant-type:jwt-bearer"},"assertion":{assertion}}
 req,e:=http.NewRequestWithContext(ctx,"POST","https://oauth2.googleapis.com/token",strings.NewReader(form.Encode()));if e!=nil{return "",ErrUnavailable}
 req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 res,e:=f.Client.Do(req);if e!=nil{return "",ErrUnavailable};defer res.Body.Close()
 var out struct{Token string `json:"access_token"`;Expires int64 `json:"expires_in"`;Type string `json:"token_type"`}
 if res.StatusCode!=200||json.NewDecoder(io.LimitReader(res.Body,65536)).Decode(&out)!=nil||out.Token==""||out.Expires<60||out.Expires>86400{return "",ErrUnavailable}
 f.token=out.Token;f.expires=now.Add(time.Duration(out.Expires)*time.Second);return f.token,nil
}
func(f *FCM) Send(ctx context.Context,m Message)error{
 if m.Token==""||(m.Realm!="provider"&&m.Realm!="customer")||m.NotificationID==""||!strings.HasPrefix(m.Path,"/booking/?realm="+m.Realm+"&id="){return ErrUnavailable}
 ctx,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 token,e:=f.access(ctx);if e!=nil{return e}
 // Data-only web push is handled once by our existing service worker. The
 // stable tag lets repeated at-least-once deliveries replace the same notice.
 raw,_:=json.Marshal(map[string]any{"message":map[string]any{"token":m.Token,"data":map[string]string{"realm":m.Realm,"notification_id":m.NotificationID,"path":m.Path,"tag":"vaghty-"+m.Realm+"-"+m.NotificationID},"webpush":map[string]any{"headers":map[string]string{"TTL":"86400","Urgency":"normal"}}}})
 req,e:=http.NewRequestWithContext(ctx,"POST","https://fcm.googleapis.com/v1/projects/"+url.PathEscape(f.Project)+"/messages:send",strings.NewReader(string(raw)));if e!=nil{return ErrUnavailable}
 req.Header.Set("Authorization","Bearer "+token);req.Header.Set("Content-Type","application/json")
 res,e:=f.Client.Do(req);if e!=nil{return ErrUnavailable};defer res.Body.Close()
 if res.StatusCode>=200&&res.StatusCode<300{var out struct{Name string `json:"name"`};if json.NewDecoder(io.LimitReader(res.Body,65536)).Decode(&out)!=nil||out.Name==""{return ErrUnavailable};return nil}
 var out struct{Error struct{Details []struct{Code string `json:"errorCode"`} `json:"details"`} `json:"error"`}
 _=json.NewDecoder(io.LimitReader(res.Body,65536)).Decode(&out)
 for _,detail:=range out.Error.Details{if detail.Code=="UNREGISTERED"{return ErrInvalidToken}}
 if res.StatusCode==401{f.mu.Lock();f.token="";f.expires=time.Time{};f.mu.Unlock()}
 return ErrUnavailable
}
