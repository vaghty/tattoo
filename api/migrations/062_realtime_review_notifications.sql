-- In-app notifications share the same durable, realm-scoped inbox as booking
-- events. Never copy comment text, customer identity or media into a notice.
CREATE FUNCTION notify_business_comment_created() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.state <> 'active' THEN RETURN NEW; END IF;
 INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
 SELECT owner_id,'review.comment','کامنت تازه برای کسب‌وکار',
        'برای دیدن کامنت و پاسخ دادن، گفت‌وگو را باز کن.',
        '/provider/profile/?review='||NEW.id,'review:comment:'||NEW.id
 FROM businesses WHERE id=NEW.business_id
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER notify_business_comment_created
 AFTER INSERT ON business_review_comments
 FOR EACH ROW EXECUTE FUNCTION notify_business_comment_created();

CREATE FUNCTION notify_business_reply_created() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
 root_customer bigint;
 parent_customer bigint;
 business_owner bigint;
 business_username text;
 destination text;
BEGIN
 IF NEW.state <> 'active' THEN RETURN NEW; END IF;
 SELECT c.customer_id,b.owner_id,b.username INTO root_customer,business_owner,business_username
 FROM business_review_comments c JOIN businesses b ON b.id=c.business_id
 WHERE c.id=NEW.comment_id AND c.state='active';
 IF NOT FOUND THEN RETURN NEW; END IF;
 IF NEW.parent_id IS NOT NULL THEN
  SELECT customer_id INTO parent_customer
   FROM business_review_replies WHERE id=NEW.parent_id AND comment_id=NEW.comment_id AND state='active';
 END IF;
 IF NEW.customer_id IS NOT NULL THEN
  INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
  VALUES(business_owner,'review.reply','پاسخ تازه در گفت‌وگوی کسب‌وکار',
         'گفت‌وگو را باز کن تا پاسخ تازه را ببینی.',
         '/provider/profile/?review='||NEW.comment_id,'review:reply:'||NEW.id)
  ON CONFLICT(event_key) DO NOTHING;
 END IF;
 destination:=CASE WHEN business_username IS NULL OR business_username='' THEN '/account/'
   ELSE '/business/@'||business_username||'?review='||NEW.comment_id END;
 INSERT INTO customer_notifications(customer_id,kind,title,body,href,event_key)
 SELECT recipient,'review.reply','پاسخ تازه به گفت‌وگوی تو',
        'برای دیدن پاسخ تازه، گفت‌وگو را باز کن.',destination,'review:reply:'||NEW.id||':'||recipient
 FROM (SELECT DISTINCT unnest(ARRAY[root_customer,parent_customer]) AS recipient) AS participants
 WHERE recipient IS NOT NULL AND recipient IS DISTINCT FROM NEW.customer_id
 ON CONFLICT(event_key) DO NOTHING;
 RETURN NEW;
END $$;
CREATE TRIGGER notify_business_reply_created
 AFTER INSERT ON business_review_replies
 FOR EACH ROW EXECUTE FUNCTION notify_business_reply_created();

-- Preserve the existing booking request transition and worker logic. Annotate
-- future inbox rows for standalone requests without duplicating those events.
CREATE FUNCTION notification_custom_request_label() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.kind NOT LIKE 'booking_request.%' THEN RETURN NEW; END IF;
 IF EXISTS(SELECT 1 FROM booking_requests WHERE id=split_part(NEW.event_key,':',1) AND kind='custom') THEN
  NEW.kind:='custom_'||NEW.kind;
  NEW.title:=CASE NEW.kind
    WHEN 'custom_booking_request.requested' THEN 'درخواست سرویس اختصاصی تازه'
    WHEN 'custom_booking_request.offered' THEN 'پیشنهاد سرویس اختصاصی آماده است'
    WHEN 'custom_booking_request.cancelled' THEN 'درخواست سرویس اختصاصی لغو شد'
    WHEN 'custom_booking_request.declined' THEN CASE WHEN TG_TABLE_NAME='provider_notifications'
      THEN 'مشتری پیشنهاد سرویس اختصاصی را رد کرد' ELSE 'کسب‌وکار درخواست سرویس اختصاصی را رد کرد' END
    WHEN 'custom_booking_request.expired' THEN 'مهلت درخواست سرویس اختصاصی تمام شد'
    WHEN 'custom_booking_request.payment_failed_retryable' THEN 'پرداخت بیعانهٔ سرویس اختصاصی کامل نشد'
    ELSE NEW.title END;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER notification_custom_request_label
 BEFORE INSERT ON provider_notifications FOR EACH ROW EXECUTE FUNCTION notification_custom_request_label();
CREATE TRIGGER notification_custom_request_label
 BEFORE INSERT ON customer_notifications FOR EACH ROW EXECUTE FUNCTION notification_custom_request_label();
