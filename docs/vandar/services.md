# Vandar public service catalogue

Snapshot: **2026-10-21**. Coverage: **195 linked documentation URLs**, **194 distinct sections**, plus the public Postman collection (**150 requests**). Every linked section was recovered, including sections expanded within another page of the same group. These counts include overview/error/redirect sections and are **not** an API-operation count. Raw upstream pages and example credentials are not committed.

Read [the integration design](README.md), [implementation cards](implementation.md), and [acceptance plan](testing.md) for project-specific decisions. The [manifest](sources.json) records source hashes and each endpoint example. This inventory covers the public documentation reachable from its navigation; it does not claim access to private merchant contracts or every bank's activation terms.

## Service selection

| Family | Intended use | Delivery priority |
| --- | --- | --- |
| Introduction, refresh, errors, Postman | Credentials, request budgets, contract fixtures | Core VD-01/02/09 |
| Business / IAM | Verify merchant context and operators; never substitute remote IAM for app customer authorization | Preflight; read-only when authorized |
| Business balance and transactions | Custody, liquidity, reconciliation, orphan payment recovery | Core VD-10 |
| IPG | Top-up, booking remainder, current SMS purchase | Core VD-02/05/06 |
| IPG refund | Original-card source returns and partial returns | Core VD-08, merchant-unit gate |
| Ordinary settlement / bank health / cancel | Provider earnings, bank progress, cancellation and returns | Core VD-08/10 |
| Batch settlement | Efficient submission of already-authorized individual payouts | Optional VD-16D |
| Queued settlement | Vendor liquidity-waiting queue with downstream settlement tracking | Optional VD-16D |
| Avand accounts/statements/labels | Business-bank liquidity, statement operations and account-funded settlement | Optional VD-16C |
| Identified deposits and suspicious transfers | Customer-linked bank-transfer funding | Optional VD-16C |
| Direct-debit banks/mandates/withdrawals/refunds | Explicit bank consent, user-initiated funding, separate refund rail | Optional VD-16B |
| Customers (individual/legal), custom fields | Remote owner mapping when customer-linked services require it | Optional VD-16A/E |
| Customer wallet and transactions | Remote accounting records; not the platform ledger authority | Disabled unless a specific merchant workflow requires a reconciled mirror |
| Registered-customer KYC/Shahkar | Checks tied to a remote customer record | Optional alternative to unregistered checks; never mix response schemas |
| Customer IBAN/card management and conversion | Verified beneficiary metadata and convenience conversion | Optional VD-16A; no PAN/CVV/PIN storage expansion by default |
| Unregistered KYC/Shahkar/national-code/IBAN match | Legal identity and owned mobile/bank verification | Core VD-07; nid lookup only if needed |
| FIDA/company/signatory inquiry | Foreign or legal-entity beneficiary eligibility | Optional VD-16E |
| Postal code / national-card photo / card inquiry | Extra identity/location evidence | Only for a defined need; avoid unnecessary PII collection |
| Ravand config/static lists/steps | Enable and configure separate embedded banking product | Optional VD-16F |
| Ravand cardholder/hosted issuance | Account/card application, private evidence and bank review | Optional VD-16F |
| Ravand activate/PIN/block/reissue/status | Physical bank-card lifecycle | Optional VD-16F |
| Ravand card transfer/bank transfer/statement | Bank-account operations, distinct from ordinary provider payout | Optional VD-16F |
| Ravand credit | Bank credit limits, spending and repayment | Separate approved product, VD-16G |
| Ravand direct debit | Grants over its own bank-account product | Optional VD-16G; distinct from subscription API mandates |

## Documentation discrepancies to resolve

1. Customer overview advertises v2 create/update; individual/legal detail examples use v3. Preserve evidence for the merchant-supported choice.
2. Customer-wallet deposit/withdraw examples spell the method `POT`; the overview says POST. This is a documentation typo, not an HTTP method to implement.
3. IPG overview prose mentions older versions while its endpoint URLs use v4. The app uses v4; verify through exact endpoint fixtures.
4. Refund `amount` lacks an explicit denomination; neither example magnitude nor another API's unit is sufficient evidence.
5. Customer-wallet amounts and some batch/queued fields similarly require independent unit confirmation before adoption.
6. Cash-in overview restricts availability to legal-business embedded banking, while some descriptions/examples cover Vandar-account destinations. Confirm current merchant eligibility.
7. Several types differ between parameter tables and examples (numeric/string IDs, IBAN match result, date formats). Parse deliberately using a supported contract; do not broadly coerce all values.
8. Ravand generic transfer inquiry lists `SUCCEED` for both successful and unsuccessful descriptions. Treat this as an unresolved enum typo; do not map an error description to success.
9. Ravand upload prose and MIME list differ about video formats; use the actual provider-specific accepted fixture before exposing uploads.
10. Signature protocols differ by service. Do not reuse direct-debit test keys or infer payout/refund authentication from cash-in/Ravand.
11. Postman has fewer requests than documentation sections and is a separate snapshot, not an assurance that every latest endpoint/version is represented. It uses POST for wallet deposit/withdraw, v2 for customer creation/update, and GET for customer transactions where the detail-page example says POST. It also contains extra cash-in-code creation and national-code/IBAN paths. Do not silently treat either snapshot as the complete current merchant contract; confirm these differences before implementing optional services.

## Complete section index

The third column reproduces **method/path identifiers from the published request examples**, not tested live commands. A dash indicates an overview, errors, webhook/step description, or a section that links to another operation. Relative API paths normally use `https://api.vandar.io`; absolute IPG, batch, subscription and Ravand redirect URLs retain their own hosts. Placeholder spelling and example query parameters are intentionally preserved for review.


### avand_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| عملیات حساب | [avand_service/account_operation](https://docs.vandar.io/avand_service/account_operation) | — |
| موجودی حساب | [avand_service/account_operation/balance](https://docs.vandar.io/avand_service/account_operation/balance) | `GET v3/business/:business/settlement/account/:iban/last-balance` |
| صورتحساب لحظه‌ای | [avand_service/account_operation/realtime_statement](https://docs.vandar.io/avand_service/account_operation/realtime_statement) | `GET /v3/business/:business/settlement/account/realtime-statement` |
| ثبت تسویه | [avand_service/account_operation/settlement](https://docs.vandar.io/avand_service/account_operation/settlement) | — |
| صورتحساب | [avand_service/account_operation/statement](https://docs.vandar.io/avand_service/account_operation/statement) | `GET /v3/business/:business/settlement/account/statement` |
| آوند | [avand_service/avand](https://docs.vandar.io/avand_service/avand) | — |
| واریز شناسه‌دار | [avand_service/cash_in_by_code](https://docs.vandar.io/avand_service/cash_in_by_code) | — |
| دریافت شناسه واریز کسب‌وکار | [avand_service/cash_in_by_code/business_cash_in_code](https://docs.vandar.io/avand_service/cash_in_by_code/business_cash_in_code) | `GET /v3/business/:business/cash-in/code` |
| دریافت شناسه واریز مشتریان | [avand_service/cash_in_by_code/customer_cash_in_code](https://docs.vandar.io/avand_service/cash_in_by_code/customer_cash_in_code) | — |
| لیست تراکنش‌های مشکوک | [avand_service/cash_in_by_code/suspicious_list](https://docs.vandar.io/avand_service/cash_in_by_code/suspicious_list) | `GET /v3/business/:business/cash-in/suspicious-payment` |
| تایید یا رد تراکنش مشکوک | [avand_service/cash_in_by_code/suspicious_payment](https://docs.vandar.io/avand_service/cash_in_by_code/suspicious_payment) | `POST /v3/business/:business/cash-in/suspicious-payment/:id` |
| لیست تراکنش‌های واریز شناسه دار | [avand_service/cash_in_by_code/transaction_list](https://docs.vandar.io/avand_service/cash_in_by_code/transaction_list) | `GET /v3/business/:business/cash-in/pic/transactions` |
| وب هوک | [avand_service/cash_in_by_code/webhook](https://docs.vandar.io/avand_service/cash_in_by_code/webhook) | — |
| عملیات تراکنش | [avand_service/transaction_operation](https://docs.vandar.io/avand_service/transaction_operation) | — |
| حذف لیبل تراکنش | [avand_service/transaction_operation/delete](https://docs.vandar.io/avand_service/transaction_operation/delete) | `DELETE /v3/business/:business/settlement/account/:iban/transaction/:tracking_code/label` |
| ثبت لیبل تراکنش | [avand_service/transaction_operation/store](https://docs.vandar.io/avand_service/transaction_operation/store) | `POST /v3/business/:business/settlement/account/:iban/transaction/:tracking_code/label` |

### business_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| کسب و کار | [business_service/business](https://docs.vandar.io/business_service/business) | — |
| اطلاعات کسب و کار | [business_service/business/list](https://docs.vandar.io/business_service/business/list) | `GET /v2/business/:business` |
| کاربران کسب و کار | [business_service/business/users](https://docs.vandar.io/business_service/business/users) | `GET /v2/business/:business/iam?page=1&per_page=10` |

### customers_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| احراز هویت | [customers_service/authentication](https://docs.vandar.io/customers_service/authentication) | — |
| KYC | [customers_service/authentication/kyc](https://docs.vandar.io/customers_service/authentication/kyc) | `POST /v3/business/:business/customers/:customer/authentication/kyc` |
| شاهکار | [customers_service/authentication/shahkar](https://docs.vandar.io/customers_service/authentication/shahkar) | `POST /v3/business/:business/customers/:customer/authentication/shahkar` |
| کارت | [customers_service/cards](https://docs.vandar.io/customers_service/cards) | — |
| ثبت شماره کارت | [customers_service/cards/create](https://docs.vandar.io/customers_service/cards/create) | `POST /v3/business/:business/customers/:customer/cards` |
| تنظیم شماره کارت پیشفرض | [customers_service/cards/default](https://docs.vandar.io/customers_service/cards/default) | `POST /v3/business/:business/customers/:customer/cards/:card/set-default` |
| حذف شماره کارت | [customers_service/cards/delete](https://docs.vandar.io/customers_service/cards/delete) | `DELETE /v3/business/:business/customers/:customer/cards/:card` |
| استعلام شماره کارت | [customers_service/cards/inquiry](https://docs.vandar.io/customers_service/cards/inquiry) | `POST /v3/business/:business/customers/:customer/cards/:card/inquiry` |
| لیست شماره کارت‌ها | [customers_service/cards/list](https://docs.vandar.io/customers_service/cards/list) | `GET /v3/business/:business/customers/:customer/cards` |
| تبدیل شماره کارت به شبا | [customers_service/cards/to_iban](https://docs.vandar.io/customers_service/cards/to_iban) | `POST /v3/business/:business/customers/:customer/cards/to-iban` |
| شناسه واریز | [customers_service/cash_in_code](https://docs.vandar.io/customers_service/cash_in_code) | — |
| حذف شناسه واریز | [customers_service/cash_in_code/destroy](https://docs.vandar.io/customers_service/cash_in_code/destroy) | `DELETE /v3/business/:business/customers/:customer/cash-in-code/destroy` |
| لیست شناسه واریز | [customers_service/cash_in_code/list](https://docs.vandar.io/customers_service/cash_in_code/list) | `GET /v3/business/:business/customers/:customer/cash-in-code` |
| مشتریان | [customers_service/customers](https://docs.vandar.io/customers_service/customers) | — |
| ثبت مشتری حقیقی | [customers_service/customers/create_individual](https://docs.vandar.io/customers_service/customers/create_individual) | `POST /v3/business/:business/customers` |
| ثبت مشتری حقوقی | [customers_service/customers/create_legal](https://docs.vandar.io/customers_service/customers/create_legal) | `POST /v3/business/:business/customers` |
| حذف مشتری | [customers_service/customers/delete](https://docs.vandar.io/customers_service/customers/delete) | `DELETE /v2/business/:business/customers/:customer` |
| ویرایش اطلاعات مشتری حقیقی | [customers_service/customers/edit_individual](https://docs.vandar.io/customers_service/customers/edit_individual) | `PUT /v3/business/:business/customers/:customer` |
| ویرایش اطلاعات مشتری حقوقی | [customers_service/customers/edit_legal](https://docs.vandar.io/customers_service/customers/edit_legal) | `PUT /v3/business/:business/customers/:customer` |
| لیست مشتریان | [customers_service/customers/list](https://docs.vandar.io/customers_service/customers/list) | `GET /v2/business/:business/customers` |
| نمایش اطلاعات مشتری | [customers_service/customers/show](https://docs.vandar.io/customers_service/customers/show) | `GET /v2/business/:business/customers/:customer` |
| فیلد اختصاصی | [customers_service/field](https://docs.vandar.io/customers_service/field) | — |
| ثبت فیلد | [customers_service/field/create](https://docs.vandar.io/customers_service/field/create) | `POST /v2/business/:business/customers/fields` |
| حذف فیلد | [customers_service/field/delete](https://docs.vandar.io/customers_service/field/delete) | `DELETE /v2/business/:business/customers/fields/:field_id` |
| ویرایش فیلد | [customers_service/field/edit](https://docs.vandar.io/customers_service/field/edit) | `PUT /v2/business/:business/customers/fields/:field_id` |
| لیست فیلدها | [customers_service/field/list](https://docs.vandar.io/customers_service/field/list) | `GET /v2/business/:business/customers/fields` |
| نمایش فیلد | [customers_service/field/show](https://docs.vandar.io/customers_service/field/show) | `GET /v2/business/:business/customers/fields/:field_id` |
| شبا | [customers_service/ibans](https://docs.vandar.io/customers_service/ibans) | — |
| ثبت شماره شبا | [customers_service/ibans/create](https://docs.vandar.io/customers_service/ibans/create) | `POST /v3/business/:business/customers/:customer/ibans` |
| تنظیم شماره شبا پیشفرض | [customers_service/ibans/default](https://docs.vandar.io/customers_service/ibans/default) | `POST /v3/business/:business/customers/:customer/ibans/:iban/set-default` |
| حذف شماره شبا | [customers_service/ibans/delete](https://docs.vandar.io/customers_service/ibans/delete) | `DELETE /v3/business/:business/customers/:customer/ibans/:iban` |
| استعلام شماره شبا | [customers_service/ibans/inquiry](https://docs.vandar.io/customers_service/ibans/inquiry) | `POST /v3/business/:business/customers/:customer/ibans/:iban/inquiry` |
| لیست شماره شبا‌ها | [customers_service/ibans/list](https://docs.vandar.io/customers_service/ibans/list) | `GET /v3/business/:business/customers/:customer/ibans` |
| تراکنش‌ها | [customers_service/transactions](https://docs.vandar.io/customers_service/transactions) | — |
| لیست تراکنش‌ها | [customers_service/transactions/list](https://docs.vandar.io/customers_service/transactions/list) | `POST /v2/business/:business/customers/:customer/transactions` |
| حساب کاربری | [customers_service/wallet](https://docs.vandar.io/customers_service/wallet) | — |
| موجودی حساب کاربری | [customers_service/wallet/balance](https://docs.vandar.io/customers_service/wallet/balance) | `GET /v2/business/:business/customers/:customer/wallet` |
| واریز به حساب کاربری | [customers_service/wallet/deposit](https://docs.vandar.io/customers_service/wallet/deposit) | `POT /v2/business/:business/customers/:customer/wallet/deposit` — method typo; see note 2 |
| برداشت از حساب کاربری | [customers_service/wallet/withdraw](https://docs.vandar.io/customers_service/wallet/withdraw) | `POT /v2/business/:business/customers/:customer/wallet/withdraw` — method typo; see note 2 |

### direct_debit_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| بانک‌ها | [direct_debit_service/banks](https://docs.vandar.io/direct_debit_service/banks) | — |
| لیست بانک‌های فعال کسب‌وکار | [direct_debit_service/banks/business](https://docs.vandar.io/direct_debit_service/banks/business) | `GET /v3/business/:business/subscription/banks/actives` |
| پرداخت خودکار | [direct_debit_service/direct_debit](https://docs.vandar.io/direct_debit_service/direct_debit) | — |
| مجوز پرداخت از حساب | [direct_debit_service/mandate](https://docs.vandar.io/direct_debit_service/mandate) | — |
| گزارش محاسبات تجمیعی مجوز | [direct_debit_service/mandate/calculation](https://docs.vandar.io/direct_debit_service/mandate/calculation) | `GET /v3/business/:business/subscription/authorization/:authorization_id/calculation` |
| ایجاد مجوز | [direct_debit_service/mandate/create](https://docs.vandar.io/direct_debit_service/mandate/create) | `POST /v3/business/:business/subscription/authorization/store` |
| خطاها | [direct_debit_service/mandate/errors](https://docs.vandar.io/direct_debit_service/mandate/errors) | — |
| لیست مجوزها | [direct_debit_service/mandate/index](https://docs.vandar.io/direct_debit_service/mandate/index) | `GET /v3/business/:business/subscription/authorization` |
| انتقال کاربر به بانک | [direct_debit_service/mandate/redirect](https://docs.vandar.io/direct_debit_service/mandate/redirect) | `GET https://subscription.vandar.io/authorizations/:token` |
| انتقال کاربر به بانک جهت ویرایش مجوز | [direct_debit_service/mandate/redirect_for_update](https://docs.vandar.io/direct_debit_service/mandate/redirect_for_update) | `GET https://subscription.vandar.io/authorizations/update/:token` |
| لغو مجوز | [direct_debit_service/mandate/revoke](https://docs.vandar.io/direct_debit_service/mandate/revoke) | `DELETE /v3/business/:business/subscription/authorization/:authorization_id` |
| نمایش جزییات یک مجوز | [direct_debit_service/mandate/search](https://docs.vandar.io/direct_debit_service/mandate/search) | `GET /v3/business/:business/subscription/authorization/:authorization_id/search` |
| ویرایش مجوز | [direct_debit_service/mandate/update](https://docs.vandar.io/direct_debit_service/mandate/update) | `PUT /v3/business/:business/subscription/authorization/:authorization_id` |
| تایید مجوز | [direct_debit_service/mandate/verify](https://docs.vandar.io/direct_debit_service/mandate/verify) | `PATCH /v3/business/:business/subscription/authorization/:authorization_id/verify` |
| استرداد وجه | [direct_debit_service/refund](https://docs.vandar.io/direct_debit_service/refund) | — |
| ثبت درخواست استرداد وجه | [direct_debit_service/refund/create](https://docs.vandar.io/direct_debit_service/refund/create) | `POST /v3/business/:business/subscription/refunds` |
| لیست استرداد وجه‌های ثبت شده | [direct_debit_service/refund/index](https://docs.vandar.io/direct_debit_service/refund/index) | `GET /v3/business/:business/subscription/refunds` |
| نمایش یک استرداد وجه | [direct_debit_service/refund/show](https://docs.vandar.io/direct_debit_service/refund/show) | `GET /v3/business/:business/subscription/refunds/:refund_id` |
| پرداخت از حساب | [direct_debit_service/withdrawal](https://docs.vandar.io/direct_debit_service/withdrawal) | — |
| انصراف از برداشت وجه | [direct_debit_service/withdrawal/cancel](https://docs.vandar.io/direct_debit_service/withdrawal/cancel) | `PUT /v3/business/:business/subscription/withdrawal/:withdrawal_id` |
| ثبت درخواست برداشت وجه | [direct_debit_service/withdrawal/create](https://docs.vandar.io/direct_debit_service/withdrawal/create) | `POST /v3/business/:business/subscription/withdrawal/store` |
| خطاها | [direct_debit_service/withdrawal/errors](https://docs.vandar.io/direct_debit_service/withdrawal/errors) | — |
| تراکنش‌های برداشت وجه‌ | [direct_debit_service/withdrawal/index](https://docs.vandar.io/direct_debit_service/withdrawal/index) | `GET /v3/business/:business/subscription/withdrawal` |
| تراکنش های برداشت وجه یک مجوز | [direct_debit_service/withdrawal/index_with_mandate_id](https://docs.vandar.io/direct_debit_service/withdrawal/index_with_mandate_id) | `GET /v3/business/:business/subscription/withdrawal?q=:authorization_id` |
| نمایش یک برداشت وجه | [direct_debit_service/withdrawal/show](https://docs.vandar.io/direct_debit_service/withdrawal/show) | `GET /v3/business/:business/subscription/withdrawal/:withdrawal_id` |
| نمایش بر اساس شناسه پیگیری | [direct_debit_service/withdrawal/show_with_track_id](https://docs.vandar.io/direct_debit_service/withdrawal/show_with_track_id) | `GET /v3/business/:business/subscription/withdrawal/track-id/:track_id` |

### errors

| Documentation section | Source | Published request example |
| --- | --- | --- |
| خطاها | [errors](https://docs.vandar.io/errors) | — |

### inquiry_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| استعلام ها | [inquiry_service/inquiry](https://docs.vandar.io/inquiry_service/inquiry) | — |
| استعلام شماره کارت | [inquiry_service/inquiry/card](https://docs.vandar.io/inquiry_service/inquiry/card) | `POST /v3/business/:business/customers/inquiry/card` |
| تبدیل شماره کارت به شبا | [inquiry_service/inquiry/card_to_iban](https://docs.vandar.io/inquiry_service/inquiry/card_to_iban) | `POST /v3/business/:business/customers/inquiry/card-to-iban` |
| استعلام اطلاعات شرکت با شناسه ملی | [inquiry_service/inquiry/company_information](https://docs.vandar.io/inquiry_service/inquiry/company_information) | `POST /v3/business/:business/customers/inquiry/company-information` |
| استعلام اطلاعات، اشخاص و تغییرات شرکت با شناسه ملی | [inquiry_service/inquiry/company_information_signature](https://docs.vandar.io/inquiry_service/inquiry/company_information_signature) | `POST /v3/business/:business/customers/inquiry/company-information-signature` |
| استعلام صاحبین امضا شرکت با شناسه ملی | [inquiry_service/inquiry/company_signature](https://docs.vandar.io/inquiry_service/inquiry/company_signature) | `POST /v3/business/:business/customers/inquiry/company-signature` |
| استعلام هویت اتباع خارجی براساس کدفیدا | [inquiry_service/inquiry/foreigner_fida](https://docs.vandar.io/inquiry_service/inquiry/foreigner_fida) | `POST /v3/business/:business/customers/inquiry/fida` |
| استعلام شماره شبا | [inquiry_service/inquiry/iban](https://docs.vandar.io/inquiry_service/inquiry/iban) | `POST /v3/business/:business/customers/inquiry/iban` |
| KYC | [inquiry_service/inquiry/kyc_not_registered](https://docs.vandar.io/inquiry_service/inquiry/kyc_not_registered) | `POST /v3/business/:business/customers/inquiry/kyc` |
| تطبیق شماره موبایل با شماره کارت | [inquiry_service/inquiry/match_mobile_card](https://docs.vandar.io/inquiry_service/inquiry/match_mobile_card) | `POST /v3/business/:business/customers/inquiry/match-mobile-card` |
| تطبیق کدملی و شبا | [inquiry_service/inquiry/match_national_code_iban](https://docs.vandar.io/inquiry_service/inquiry/match_national_code_iban) | `POST /v3/business/:business/customers/inquiry/match-national-code-iban` |
| استعلام هویت براساس کدملی | [inquiry_service/inquiry/national_code](https://docs.vandar.io/inquiry_service/inquiry/national_code) | `POST /v3/business/:business/customers/inquiry/nid` |
| استعلام تصویر پرسنلی کارت ملی | [inquiry_service/inquiry/national_code_image](https://docs.vandar.io/inquiry_service/inquiry/national_code_image) | `POST /v3/business/:business/customers/inquiry/nid-image` |
| استعلام آدرس براساس کدپستی | [inquiry_service/inquiry/postal_code](https://docs.vandar.io/inquiry_service/inquiry/postal_code) | `POST /v3/business/:business/customers/inquiry/postal-code` |
| شاهکار | [inquiry_service/inquiry/shahkar_not_registered](https://docs.vandar.io/inquiry_service/inquiry/shahkar_not_registered) | `POST /v3/business/:business/customers/inquiry/shahkar` |

### introduction

| Documentation section | Source | Published request example |
| --- | --- | --- |
| مقدمه | [introduction](https://docs.vandar.io/introduction) | — |

### invoice_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| صورت حساب | [invoice_service/invoice](https://docs.vandar.io/invoice_service/invoice) | — |
| لیست تراکنش‌ها و تسویه‌ها | [invoice_service/invoice/transactions](https://docs.vandar.io/invoice_service/invoice/transactions) | `GET /v3/business/:business/transaction` |
| اعتبار حساب کاربری | [invoice_service/invoice/wallet](https://docs.vandar.io/invoice_service/invoice/wallet) | `GET /v2/business/:business/balance` |

### ipg_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| درگاه پرداخت IPG | [ipg_service/ipg](https://docs.vandar.io/ipg_service/ipg) | — |
| انتقال کاربر به صفحه پرداخت | [ipg_service/ipg/redirect](https://docs.vandar.io/ipg_service/ipg/redirect) | `GET https://ipg.vandar.io/v4/:token` |
| ارسال اطلاعات و دریافت توکن | [ipg_service/ipg/send](https://docs.vandar.io/ipg_service/ipg/send) | `POST https://ipg.vandar.io/api/v4/send` |
| دریافت اطلاعات تراکنش | [ipg_service/ipg/transaction](https://docs.vandar.io/ipg_service/ipg/transaction) | `POST https://ipg.vandar.io/api/v4/transaction` |
| تائید تراکنش | [ipg_service/ipg/verify](https://docs.vandar.io/ipg_service/ipg/verify) | `POST https://ipg.vandar.io/api/v4/verify` |
| استرداد وجه | [ipg_service/refund](https://docs.vandar.io/ipg_service/refund) | — |
| ثبت درخواست استرداد وجه | [ipg_service/refund/store](https://docs.vandar.io/ipg_service/refund/store) | `POST https://api.vandar.io/v3/business/:business/transaction/:transaction_id/refund` |

### payout_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| تسویه | [payout_service/settlement](https://docs.vandar.io/payout_service/settlement) | — |
| وضعیت سلامت بانک‌های سرویس تسویه | [payout_service/settlement/banks_list](https://docs.vandar.io/payout_service/settlement/banks_list) | `GET /v3/business/:business/settlement/banks` |
| لغو یک تسویه | [payout_service/settlement/cancel](https://docs.vandar.io/payout_service/settlement/cancel) | `DELETE /v4/business/:business/settlement/:track_id` |
| استعلام یک تسویه | [payout_service/settlement/inquiry](https://docs.vandar.io/payout_service/settlement/inquiry) | `GET /v4/business/:business/settlement/:track_id` |
| لیست تسویه های ثبت شده | [payout_service/settlement/list](https://docs.vandar.io/payout_service/settlement/list) | `GET /v4/business/:business/settlement` |
| ثبت درخواست تسویه | [payout_service/settlement/store](https://docs.vandar.io/payout_service/settlement/store) | `POST /v3/business/:business/settlement/store` |
| تسویه گروهی | [payout_service/settlement_batch](https://docs.vandar.io/payout_service/settlement_batch) | — |
| لیست یک تسویه گروهی | [payout_service/settlement_batch/list](https://docs.vandar.io/payout_service/settlement_batch/list) | `GET https://batch.vandar.io/api/v2/business/:business/batches?per_page=20&page=1&status=SUBMITTED` |
| جزییات یک تسویه گروهی | [payout_service/settlement_batch/show](https://docs.vandar.io/payout_service/settlement_batch/show) | `GET https://batch.vandar.io/api/v2/business/:business/batch-settlements/:batch_id` |
| ثبت درخواست تسویه گروهی | [payout_service/settlement_batch/store](https://docs.vandar.io/payout_service/settlement_batch/store) | `POST https://batch.vandar.io/api/v2/business/:business/batches-settlement` |
| تسویه در نوبت | [payout_service/settlement_queued](https://docs.vandar.io/payout_service/settlement_queued) | — |
| کنسل کردن تسویه در نوبت | [payout_service/settlement_queued/cancel](https://docs.vandar.io/payout_service/settlement_queued/cancel) | `POST /v3/business/:business/settlement/queued/cancel` |
| لیست تسویه در نوبت | [payout_service/settlement_queued/list](https://docs.vandar.io/payout_service/settlement_queued/list) | `GET /v3/business/:business/settlement/queued?page=1&status=PENDING` |
| جزییات تسویه در نوبت | [payout_service/settlement_queued/show](https://docs.vandar.io/payout_service/settlement_queued/show) | `GET https://api.vandar.io/v3/business/:business/settlement/queued/:queue_id` |
| ثبت درخواست در نوبت | [payout_service/settlement_queued/store](https://docs.vandar.io/payout_service/settlement_queued/store) | `POST /v3/business/:business/settlement/queued` |

### postman

| Documentation section | Source | Published request example |
| --- | --- | --- |
| کالکشن Postman | [postman](https://docs.vandar.io/postman) | — |

### ravand_service

| Documentation section | Source | Published request example |
| --- | --- | --- |
| صدور کارت از طریق لندینگ بانک | [ravand_service/bank_card_issue](https://docs.vandar.io/ravand_service/bank_card_issue) | — |
| انتقال به صفحه بانک | [ravand_service/bank_card_issue/redirect](https://docs.vandar.io/ravand_service/bank_card_issue/redirect) | `GET https://ravand.vandar.io/v1/redirect/card-issue/bank/:token` |
| دریافت توکن | [ravand_service/bank_card_issue/token](https://docs.vandar.io/ravand_service/bank_card_issue/token) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/card-issue/bank` |
| عملیات بانکی | [ravand_service/bank_operation](https://docs.vandar.io/ravand_service/bank_operation) | — |
| دریافت اطلاعات حساب | [ravand_service/bank_operation/accounts_info](https://docs.vandar.io/ravand_service/bank_operation/accounts_info) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/accounts-info` |
| موجودی حساب | [ravand_service/bank_operation/balance](https://docs.vandar.io/ravand_service/bank_operation/balance) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/balance` |
| دریافت صورتحساب | [ravand_service/bank_operation/bank_statement](https://docs.vandar.io/ravand_service/bank_operation/bank_statement) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/bank-statement` |
| تایید تراکنش | [ravand_service/bank_operation/confirm_otp](https://docs.vandar.io/ravand_service/bank_operation/confirm_otp) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/transfer/confirm-otp` |
| پیگیری تراکنش های پایا و ساتنا | [ravand_service/bank_operation/paya_satna_inquiry](https://docs.vandar.io/ravand_service/bank_operation/paya_satna_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/transfer/inquiry/paya-satna` |
| دریافت کد بابت | [ravand_service/bank_operation/reason](https://docs.vandar.io/ravand_service/bank_operation/reason) | `GET /v1/business/:business/ravand/reasons` |
| ارسال مجدد رمز یکبار مصرف | [ravand_service/bank_operation/retry_otp](https://docs.vandar.io/ravand_service/bank_operation/retry_otp) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/transfer/retry-otp` |
| انتقال وجه | [ravand_service/bank_operation/transfer](https://docs.vandar.io/ravand_service/bank_operation/transfer) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/transfer` |
| پیگیری تراکنش ها | [ravand_service/bank_operation/transfer_inquiry](https://docs.vandar.io/ravand_service/bank_operation/transfer_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/transfer/inquiry` |
| فعالسازی کارت | [ravand_service/card_activate](https://docs.vandar.io/ravand_service/card_activate) | — |
| انتقال به صفحه فعالسازی | [ravand_service/card_activate/redirect](https://docs.vandar.io/ravand_service/card_activate/redirect) | `GET https://ravand.vandar.io/v1/redirect/card/activate/:token` |
| دریافت توکن | [ravand_service/card_activate/token](https://docs.vandar.io/ravand_service/card_activate/token) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/activate/token` |
| مسدود سازی کارت | [ravand_service/card_block](https://docs.vandar.io/ravand_service/card_block) | — |
| انتقال به صفحه مسدودی کارت | [ravand_service/card_block/redirect](https://docs.vandar.io/ravand_service/card_block/redirect) | `GET https://ravand.vandar.io/v1/redirect/card/block/:token` |
| دریافت توکن | [ravand_service/card_block/token](https://docs.vandar.io/ravand_service/card_block/token) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/block/token` |
| تغییر رمز اول کارت | [ravand_service/card_change_pin](https://docs.vandar.io/ravand_service/card_change_pin) | — |
| انتقال به صفحه تغییر رمز اول | [ravand_service/card_change_pin/redirect](https://docs.vandar.io/ravand_service/card_change_pin/redirect) | `GET https://ravand.vandar.io/v1/redirect/card/change-pin/:token` |
| دریافت توکن | [ravand_service/card_change_pin/token](https://docs.vandar.io/ravand_service/card_change_pin/token) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/change-pin/token` |
| عملیات کارت | [ravand_service/card_operation](https://docs.vandar.io/ravand_service/card_operation) | — |
| استعلام وضعیت کارت | [ravand_service/card_operation/card_status](https://docs.vandar.io/ravand_service/card_operation/card_status) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/status?uuid=:uuid` |
| ثبت درخواست تراکنش کارت به کارت | [ravand_service/card_operation/card_transfer](https://docs.vandar.io/ravand_service/card_operation/card_transfer) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/transfer/store` |
| تایید رمز یکبار مصرف | [ravand_service/card_operation/card_transfer_confirm_otp](https://docs.vandar.io/ravand_service/card_operation/card_transfer_confirm_otp) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/transfer/confirm-otp` |
| انتقال به صفحه بانک | [ravand_service/card_operation/redirect](https://docs.vandar.io/ravand_service/card_operation/redirect) | `GET https://ravand.vandar.io/v1/redirect/card/transfer/:token` |
| صدور مجدد کارت | [ravand_service/card_reissue](https://docs.vandar.io/ravand_service/card_reissue) | — |
| تایید رمز یکبار مصرف | [ravand_service/card_reissue/confirm_otp](https://docs.vandar.io/ravand_service/card_reissue/confirm_otp) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/confirm-otp` |
| درخواست صدور مجدد کارت | [ravand_service/card_reissue/request](https://docs.vandar.io/ravand_service/card_reissue/request) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card-reissue` |
| ارسال مجدد رمز یکبار مصرف | [ravand_service/card_reissue/retry_otp](https://docs.vandar.io/ravand_service/card_reissue/retry_otp) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/retry-otp` |
| صدور کارت | [ravand_service/cardholder](https://docs.vandar.io/ravand_service/cardholder) | — |
| رهگیری مرسوله پستی (ارسال کارت) | [ravand_service/cardholder/card_post_tracking](https://docs.vandar.io/ravand_service/cardholder/card_post_tracking) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/card/post-tracking` |
| دریافت اطلاعات طرح کارت | [ravand_service/cardholder/card_template](https://docs.vandar.io/ravand_service/cardholder/card_template) | `GET /v1/business/:business/ravand/provider/:provider/card-template` |
| نهایی سازی درخواست | [ravand_service/cardholder/finalize](https://docs.vandar.io/ravand_service/cardholder/finalize) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/finalize` |
| دریافت متن ویدیو احراز هویت | [ravand_service/cardholder/get_video_caption](https://docs.vandar.io/ravand_service/cardholder/get_video_caption) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/video-caption` |
| پیگیری درخواست | [ravand_service/cardholder/inquiry](https://docs.vandar.io/ravand_service/cardholder/inquiry) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/inquiry` |
| ثبت اطلاعات متقاضی کارت | [ravand_service/cardholder/store](https://docs.vandar.io/ravand_service/cardholder/store) | `POST /v1/business/:business/ravand/provider/:provider/cardholder` |
| بروزرسانی اطلاعات متقاضی کارت | [ravand_service/cardholder/update](https://docs.vandar.io/ravand_service/cardholder/update) | `PUT /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id` |
| ارسال مدارک هویتی | [ravand_service/cardholder/upload_files](https://docs.vandar.io/ravand_service/cardholder/upload_files) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/upload` |
| پرداخت اعتباری | [ravand_service/credit](https://docs.vandar.io/ravand_service/credit) | — |
| دریافت لیست حساب‌های اعتباری | [ravand_service/credit/accounts_inquiry](https://docs.vandar.io/ravand_service/credit/accounts_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/credit/account` |
| تنظیم اعتبار | [ravand_service/credit/adjustment](https://docs.vandar.io/ravand_service/credit/adjustment) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/credit/adjustment` |
| دریافت لیست اعتبارات اختصاص  داده شده | [ravand_service/credit/adjustment_inquiry](https://docs.vandar.io/ravand_service/credit/adjustment_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/credit` |
| دریافت لیست پرداخت‌های اعتباری کاربران | [ravand_service/credit/all_payments_inquiry](https://docs.vandar.io/ravand_service/credit/all_payments_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/credit/payment` |
| تنظیم اعتبار گروهی | [ravand_service/credit/batch_adjustment](https://docs.vandar.io/ravand_service/credit/batch_adjustment) | `POST /v1/business/:business/ravand/provider/:provider/credit/adjustment` |
| دریافت لیست اعتبارات اختصاص  داده شده گروهی | [ravand_service/credit/batch_adjustment_inquiry](https://docs.vandar.io/ravand_service/credit/batch_adjustment_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/credit` |
| دریافت لیست پرداخت‌های اعتباری یک کاربر | [ravand_service/credit/payments_inquiry](https://docs.vandar.io/ravand_service/credit/payments_inquiry) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/credit/payment` |
| ثبت نام | [ravand_service/credit/register](https://docs.vandar.io/ravand_service/credit/register) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/credit/register` |
| تغییر وضعیت اعتبار | [ravand_service/credit/update_status](https://docs.vandar.io/ravand_service/credit/update_status) | `PUT /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder_id/credit/update-status` |
| پرداخت خودکار | [ravand_service/direct_debit](https://docs.vandar.io/ravand_service/direct_debit) | — |
| لیست مجوزها | [ravand_service/direct_debit/grants](https://docs.vandar.io/ravand_service/direct_debit/grants) | `GET /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder/direct-debit/grants` |
| انتقال به صفحه بانک | [ravand_service/direct_debit/redirect](https://docs.vandar.io/ravand_service/direct_debit/redirect) | `GET https://ravand.vandar.io/v1/redirect/direct-debit/grants/:token` |
| لغو مجوز | [ravand_service/direct_debit/revoke](https://docs.vandar.io/ravand_service/direct_debit/revoke) | `DELETE /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder/direct-debit/grants/:grant` |
| دریافت توکن ایجاد مجوز | [ravand_service/direct_debit/token](https://docs.vandar.io/ravand_service/direct_debit/token) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder/direct-debit/grants` |
| پرداخت از حساب | [ravand_service/direct_debit/transfer](https://docs.vandar.io/ravand_service/direct_debit/transfer) | `POST /v1/business/:business/ravand/provider/:provider/cardholder/:cardholder/direct-debit/transfers` |
| روند | [ravand_service/ravand](https://docs.vandar.io/ravand_service/ravand) | — |
| تنظیمات کسب و کار | [ravand_service/setting](https://docs.vandar.io/ravand_service/setting) | — |
| ایجاد تنظیمات | [ravand_service/setting/set_config](https://docs.vandar.io/ravand_service/setting/set_config) | `POST /v1/business/:business/ravand/set-config` |
| دریافت اطلاعات استاتیک | [ravand_service/static](https://docs.vandar.io/ravand_service/static) | — |
| لیست شهر ها | [ravand_service/static/city](https://docs.vandar.io/ravand_service/static/city) | `GET /v1/business/:business/ravand/cities` |
| لیست مدارک تحصیلی | [ravand_service/static/education](https://docs.vandar.io/ravand_service/static/education) | `GET /v1/business/:business/ravand/educations` |
| لیست صنف ها | [ravand_service/static/guild](https://docs.vandar.io/ravand_service/static/guild) | `GET /v1/business/:business/ravand/guilds` |
| لیست شغل ها | [ravand_service/static/occupations](https://docs.vandar.io/ravand_service/static/occupations) | `GET /v1/business/:business/ravand/occupations` |
| لیست استان ها | [ravand_service/static/province](https://docs.vandar.io/ravand_service/static/province) | `GET /v1/business/:business/ravand/provinces` |
| راهنمای مراحل صدور/صدور مجدد کارت | [ravand_service/step_guid](https://docs.vandar.io/ravand_service/step_guid) | — |

### refresh_token

| Documentation section | Source | Published request example |
| --- | --- | --- |
| تمدید توکن | [refresh_token](https://docs.vandar.io/refresh_token) | `POST /v3/refreshtoken` |
