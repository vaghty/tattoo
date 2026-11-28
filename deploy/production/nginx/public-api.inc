location = /v1/admin { return 404; }
location ^~ /v1/admin/ { return 404; }

# The payment return can schedule verification even though it uses GET.
location = /v1/payments/return {
    proxy_pass http://vaghty_api;
    proxy_next_upstream off;
}
location = /v1/integrations/sms/status {
    proxy_pass http://vaghty_api;
    proxy_next_upstream off;
}
location ~ ^/v1/(customer|provider)/notifications/stream$ {
    if ($vaghty_retry_read = 0) { return 405; }
    proxy_pass http://vaghty_api;
    proxy_buffering off;
    proxy_read_timeout 75s;
}
