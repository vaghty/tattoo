# OTP: compatibility and safe SMS rollout

Provider and customer requests keep the existing durable limits, separate realms, six-digit random secret, hashed challenge, registered delivery and one-time consumption. The only SMS change is a separately approved template that adapts the footer to the exact HTTPS hostname. The backend determines this origin from configured APP_ORIGIN or the site already selected and checked by SiteBoundary. It never uses an arbitrary Origin, Host, X-Forwarded-Host, phone input or tenant URL from the form as a substitution value.

## Configure after merchant approval

Keep KAVENEGAR_OTP_TEMPLATE, the existing legacy template, unchanged. Blank KAVENEGAR_OTP_DOMAIN_TEMPLATE preserves the current delivery. In Kavenegar's verification console, submit a separate template with website source, SMS and a short local-language introduction. Use these exact placeholders in the proposed template, with no trailing text, punctuation or whitespace after the last line:

    کد ورود به وقتی: %token

    @%token2 #%token

The lookup's token contains the six ASCII digits, including any leading zero. token2 carries only the validated DNS hostname, up to 100 characters; no scheme, port, authority, path or embedded separators beyond DNS label separators. HTTPS IP or dev origins, unsupported DNS shapes and unconfigured rollout use the legacy template by choice before making a vendor request. Ensure the public tenant rollout is enabled for tenant tests; an active provider site and permitted customer realm determine the exact tenant host. The server does not send an alternate SMS on an ambiguous response, timeout, rejection or failed approval.

The existing read-only operator preflight also checks approval and the exact raw footer in domain-template metadata if configured. Approval and source inspection are not proof of delivered content: confirm that Kavenegar preserves newline, ASCII hostname including tenant dots/hyphens, leading zero and the footer on the target carriers. Test with consenting test recipients and approved staging credentials. Do not copy actual phone numbers, OTP values or merchant keys to logs or proof files.

Sources: [Kavenegar REST verification lookup and template syntax](https://kavenegar.com/rest.html), [official Kavenegar Java SDK's token2 overload](https://github.com/kavenegar/kavenegar-java/blob/master/src/main/java/com/kavenegar/sdk/KavenegarApi.java), [Chrome WebOTP](https://developer.chrome.com/docs/identity/web-apis/web-otp), [Apple domain-bound AutoFill](https://developer.apple.com/documentation/security/enabling-autofill-for-domain-bound-sms-codes).

## Verify and roll back

1. Confirm both template approvals with the existing staging SMS preflight. Leave rollout off unless the dedicated template meets the rendering contract. Do not switch a merchant directly to an unapproved template.
2. With real HTTPS, inspect the rendered message locally on a consenting Android Chrome tester and iPhone Safari tester on apex and a tenant; browser consent or keyboard suggestions can still require a tap. Installed PWAs and desktop companion flows depend on OS/browser support. Firefox/unsupported/in-app environments and carrier effects are manual-entry fallbacks until explicitly verified.
3. Exercise invalid/expired code, resend, changing phone and back navigation, with both Persian/Arabic digits and a pasted ASCII code. Ensure no attempt is submitted twice and no booking/payment is created merely because identity was verified.
4. To roll back template delivery, clear KAVENEGAR_OTP_DOMAIN_TEMPLATE and restart under normal release controls. The standard verification route and challenges remain valid under their existing expiry/rate rules. No migrations or vendor configuration writes are required by the app.

## Review and evidence

- Friction 3/3: optional exact-host template enables supported OS handoff without changing existing manual phone/login routes.
- Security and recovery 3/3: configured origin only, authoritative subdomain resolution, unchanged realm/rate/CSRF, one outbound lookup, no retry after unknown delivery.
- Accessibility and mobile 2/2 at protocol level: valid native format, no requirement to type from memory, manual fallback remains. Browser UI is measured separately.
- Evidence 1/2: automated fake vendor acceptance covers apex, tenant, malformed/unsupported host, legacy behavior, rejection and network failure. Isolated HTTP regression covers apex/tenant and spoofed headers.

Prototype scope: 9/10 under this rubric. The withheld evidence point requires Kavenegar template approval, literal carrier rendering and real-device validation. This is not a measured live AutoFill or carrier-coverage score.
