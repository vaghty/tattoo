package shop

import (
 "context"
 "encoding/json"
 "fmt"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "vaghty.com/barbers/internal/publicsite"
)

type PrivateBookingParty struct { Name string `json:"name"`; Phone string `json:"phone"` }
type PrivateBookingBusiness struct { ID string `json:"id"`; Name string `json:"name"`; Address string `json:"address"`; Username string `json:"username"` }
type PrivateBookingMoney struct { Total string `json:"total_rial"`; Online string `json:"online_rial"`; Offline string `json:"offline_rial"` }
type PrivateBookingCalendar struct { Title string `json:"title"`; Description string `json:"description"`; Location string `json:"location"`; Start time.Time `json:"start"`; End time.Time `json:"end"` }
type BookingDeliveryCapabilities struct { SMSEnabled bool `json:"sms_enabled"`; SMSRecoveryEnabled bool `json:"sms_recovery_enabled"`; PushEnabled bool `json:"push_enabled"` }
type BookingDetails struct {
 ID string `json:"id"`; Realm string `json:"realm"`; Status string `json:"status"`; Version int64 `json:"version"`
 Start time.Time `json:"starts_at"`; End time.Time `json:"ends_at"`; CreatedAt time.Time `json:"created_at"`
 Services []Service `json:"services"`; Business PrivateBookingBusiness `json:"business"`
 Customer PrivateBookingParty `json:"customer"`; Provider PrivateBookingParty `json:"provider"`
 Delivery BookingDeliveryCapabilities `json:"delivery"`; Money PrivateBookingMoney `json:"money"`; Calendar PrivateBookingCalendar `json:"calendar"`; ManageHref string `json:"manage_href"`
}

// BookingDetails never derives ownership from a CRM phone. Existing cancelled or
// unpublished obligations remain readable by their actual participant.
func (s Store) BookingDetails(ctx context.Context, realm string, actor int64, id string) (BookingDetails,error) {
 out:=BookingDetails{Realm:realm,Services:[]Service{}}
 if realm!="provider" && realm!="customer" { return out,ErrMissing }
 var raw, customerPhone, businessPhone []byte
 var serviceName string
 e:=s.DB.QueryRow(ctx,`SELECT a.id,a.status,a.version,a.starts_at,a.ends_at,a.created_at,a.services,b.id,b.document->>'name',COALESCE(b.document->>'address',''),b.username,
 COALESCE(NULLIF(cu.name,''),c.name),COALESCE(cu.phone_cipher,c.phone_cipher),
 COALESCE(NULLIF(b.document->>'owner_name',''),NULLIF(p.name,''),b.document->>'name'),sc.phone_cipher,
 COALESCE(a.price_rial::text,''),a.online_rial::text,a.offline_rial::text,a.service_name
 FROM appointments a JOIN businesses b ON b.id=a.business_id JOIN providers p ON p.id=b.owner_id
 JOIN shop_clients c ON c.id=a.client_id AND c.business_id=b.id LEFT JOIN customers cu ON cu.id=a.customer_id
 LEFT JOIN sms_contacts sc ON sc.provider_id=b.owner_id
 WHERE a.id=$1 AND (($2='customer' AND a.customer_id=$3) OR ($2='provider' AND b.owner_id=$3))
 AND ($4='' OR a.business_id=$4)`,id,realm,actor,publicsite.From(ctx).BusinessID).Scan(&out.ID,&out.Status,&out.Version,&out.Start,&out.End,&out.CreatedAt,&raw,&out.Business.ID,&out.Business.Name,&out.Business.Address,&out.Business.Username,&out.Customer.Name,&customerPhone,&out.Provider.Name,&businessPhone,&out.Money.Total,&out.Money.Online,&out.Money.Offline,&serviceName)
 if e==pgx.ErrNoRows { return out,ErrMissing };if e!=nil { return out,e }
 if e=json.Unmarshal(raw,&out.Services);e!=nil { return out,e };if out.Services==nil {out.Services=[]Service{}}
 // A held quote is not a confirmed appointment/contact-sharing authorization.
 if out.Status!="held" && out.Status!="pending" {
  if len(customerPhone)>0 {out.Customer.Phone,e=s.Identity.ReadContact(customerPhone);if e!=nil{return out,e}}
  if len(businessPhone)>0 {out.Provider.Phone,e=s.Identity.ReadContact(businessPhone);if e!=nil{return out,e}}
 }
 out.ManageHref="/booking/?realm="+realm+"&id="+out.ID
 out.Calendar=PrivateBookingCalendar{Title:serviceName+" | "+out.Business.Name,Description:"نوبت وقتی: "+out.ID,Location:out.Business.Address,Start:out.Start,End:out.End}
 return out,nil
}

func calendarText(v string) string {
 v=strings.ReplaceAll(v,"\r","");v=strings.ReplaceAll(v,"\\","\\\\");v=strings.ReplaceAll(v,"\n","\\n");v=strings.ReplaceAll(v,";","\\;");return strings.ReplaceAll(v,",","\\,")
}

// CalendarICS returns a private authenticated download. UTC avoids ambiguous
// local clock transitions; a stable UID makes explicit re-import predictable.
func (d BookingDetails) CalendarICS() string {
 status:="CONFIRMED";if d.Status=="cancelled" {status="CANCELLED"}
 lines:=[]string{"BEGIN:VCALENDAR","VERSION:2.0","PRODID:-//Vaghty//Private booking//FA","CALSCALE:GREGORIAN","BEGIN:VEVENT",
 "UID:"+calendarText(d.ID)+"@vaghty","DTSTAMP:"+d.CreatedAt.UTC().Format("20060102T150405Z"),
 "DTSTART:"+d.Start.UTC().Format("20060102T150405Z"),"DTEND:"+d.End.UTC().Format("20060102T150405Z"),
 fmt.Sprintf("SEQUENCE:%d",d.Version),"STATUS:"+status,"SUMMARY:"+calendarText(d.Calendar.Title),
 "DESCRIPTION:"+calendarText(d.Calendar.Description),"LOCATION:"+calendarText(d.Calendar.Location),"END:VEVENT","END:VCALENDAR"}
 folded:=[]string{}
 for _,line:=range lines {
  part:=""
  for _,r:=range line {if len(part)+len(string(r))>75 {folded=append(folded,part);part=" "};part+=string(r)}
  folded=append(folded,part)
 }
 return strings.Join(folded,"\r\n")+"\r\n"
}
