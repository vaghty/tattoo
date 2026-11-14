package push

import(
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "strconv"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
 "vaghty.com/barbers/internal/postgres"
)

type Store struct{DB *pgxpool.Pool;Sender Sender}
type work struct{Realm string `json:"realm"`;ID int64 `json:"notification_id"`;Actor int64 `json:"actor_id"`;Installation string `json:"installation_id,omitempty"`;Session string `json:"session_id,omitempty"`}
func table(realm string)(string,string,error){if realm=="provider"{return "provider_notifications","provider_id",nil};if realm=="customer"{return "customer_notifications","customer_id",nil};return "","",ErrUnavailable}
func decodeWork(job *postgres.Job)(work,error){var w work;if json.Unmarshal(job.Payload,&w)!=nil||w.ID<1||w.Actor<1{return w,ErrUnavailable};_,_,e:=table(w.Realm);return w,e}
// Expand records per-device work atomically. A lease replay cannot fan out twice.
func(s *Store)Expand(ctx context.Context,job *postgres.Job)error{
 w,e:=decodeWork(job);if e!=nil{return e};t,owner,_:=table(w.Realm)
 return postgres.InTx(ctx,s.DB,func(tx pgx.Tx)error{
  var fresh bool
  if e:=tx.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM "+t+" WHERE id=$1 AND "+owner+"=$2 AND created_at>clock_timestamp()-interval '24 hours')",w.ID,w.Actor).Scan(&fresh);e!=nil{return e};if !fresh{return nil}
  rows,e:=tx.Query(ctx,`SELECT d.installation_id,d.session_id FROM notification_devices d JOIN auth_sessions a ON a.id=d.session_id WHERE d.realm=$1 AND a.realm=$1 AND d.transport='fcm' AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND (($1='provider' AND a.provider_id=$2) OR ($1='customer' AND a.customer_id=$2)) ORDER BY d.installation_id LIMIT 101`,w.Realm,w.Actor);if e!=nil{return e}
  items:=[]work{}
  for rows.Next(){item:=w;if e=rows.Scan(&item.Installation,&item.Session);e!=nil{rows.Close();return e};items=append(items,item)}
  rows.Close();if e=rows.Err();e!=nil{return e};if len(items)>100{return ErrUnavailable}
  for _,item:=range items{
   if _,e=tx.Exec(ctx,`INSERT INTO notification_push_deliveries(realm,notification_id,installation_id,session_id) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`,item.Realm,item.ID,item.Installation,item.Session);e!=nil{return e}
   payload,_:=json.Marshal(item)
   if e=postgres.Enqueue(ctx,tx,"notification.push.device",fmt.Sprintf("notification:push:device:%s:%d:%s",item.Realm,item.ID,item.Installation),payload,time.Now());e!=nil{return e}
  };return nil
 })
}
// Deliver uses a durable fenced job lease and persisted per-device state. It never
// holds a database connection across FCM I/O. The foreground receipt cutoff is
// this decision, not a guess based on whether an SSE socket appears connected.
func(s *Store)Deliver(ctx context.Context,job *postgres.Job)error{
 w,e:=decodeWork(job);if e!=nil||w.Installation==""||w.Session==""{return ErrUnavailable};t,owner,_:=table(w.Realm)
 var token,href,state string;var permitted,received bool
 e=s.DB.QueryRow(ctx,`SELECT d.token,n.href,p.state,
 a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND n.created_at>clock_timestamp()-interval '24 hours',
 EXISTS(SELECT 1 FROM notification_receipts r WHERE r.realm=$1 AND r.notification_id=$2 AND r.installation_id=$3 AND r.session_id=$4)
 FROM notification_push_deliveries p JOIN notification_devices d ON d.installation_id=p.installation_id AND d.realm=p.realm AND d.session_id=p.session_id
 JOIN auth_sessions a ON a.id=d.session_id JOIN `+t+` n ON n.id=p.notification_id
 WHERE p.realm=$1 AND p.notification_id=$2 AND p.installation_id=$3 AND p.session_id=$4 AND n.`+owner+`=$5 AND a.realm=$1 AND (($1='provider' AND a.provider_id=$5) OR ($1='customer' AND a.customer_id=$5))`,w.Realm,w.ID,w.Installation,w.Session,w.Actor).Scan(&token,&href,&state,&permitted,&received)
 if e==pgx.ErrNoRows{return s.mark(ctx,w,"suppressed","session.changed")};if e!=nil{return e}
 if state!="pending"{return nil};if !permitted||received{return s.mark(ctx,w,"suppressed","foreground.or.expired")}
 if s.Sender==nil{return ErrUnavailable}
 if _,e=s.DB.Exec(ctx,`UPDATE notification_push_deliveries SET attempts=attempts+1,updated_at=clock_timestamp() WHERE realm=$1 AND notification_id=$2 AND installation_id=$3 AND state='pending'`,w.Realm,w.ID,w.Installation);e!=nil{return e}
 e=s.Sender.Send(ctx,Message{Token:token,Realm:w.Realm,NotificationID:strconv.FormatInt(w.ID,10),Path:href})
 if errors.Is(e,ErrInvalidToken){
  return postgres.InTx(ctx,s.DB,func(tx pgx.Tx)error{
   if _,err:=tx.Exec(ctx,`DELETE FROM notification_devices WHERE realm=$1 AND installation_id=$2 AND session_id=$3 AND token=$4`,w.Realm,w.Installation,w.Session,token);err!=nil{return err}
   _,err:=tx.Exec(ctx,`UPDATE notification_push_deliveries SET state='invalid',last_error_code='token.invalid',updated_at=clock_timestamp() WHERE realm=$1 AND notification_id=$2 AND installation_id=$3`,w.Realm,w.ID,w.Installation);return err
  })
 }
 if e!=nil{_ =s.mark(ctx,w,"pending","delivery.retry");return ErrUnavailable}
 return s.mark(ctx,w,"sent","")
}
func(s *Store)mark(ctx context.Context,w work,state,code string)error{
 _,e:=s.DB.Exec(ctx,`UPDATE notification_push_deliveries SET state=$4,last_error_code=$5,updated_at=clock_timestamp() WHERE realm=$1 AND notification_id=$2 AND installation_id=$3 AND state='pending'`,w.Realm,w.ID,w.Installation,state,code);return e
}
