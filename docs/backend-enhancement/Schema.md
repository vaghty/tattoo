# Migration evidence

DDL inventory, including historical changes. Counts reflect explicit statements, not final live objects. Reconcile dynamic SQL, drops, renames, defaults, constraints and implicit indexes using the catalog in Data.md.

|Migration|CREATE TABLE|ALTER TABLE|Explicit index creates|
|---|---|---|---:|
|[001_foundation.sql](../../api/migrations/001_foundation.sql)|command_results, jobs, audit_entries||1|
|[002_identity.sql](../../api/migrations/002_identity.sql)|customers, providers, otp_challenges, auth_sessions, auth_refresh_tokens||3|
|[003_provider_workspace.sql](../../api/migrations/003_provider_workspace.sql)|businesses, locations, practitioners, shop_clients, appointments, shop_events||2|
|[004_daily_operations.sql](../../api/migrations/004_daily_operations.sql)|profile_views|appointments, appointments, appointments, appointments, appointments, appointments|1|
|[005_media.sql](../../api/migrations/005_media.sql)|shop_media, shop_media_profile, shop_content||1|
|[006_client_archive.sql](../../api/migrations/006_client_archive.sql)||shop_clients|0|
|[007_usernames.sql](../../api/migrations/007_usernames.sql)|business_usernames|businesses, businesses, businesses, businesses, businesses, business_usernames, business_usernames, businesses|1|
|[008_customer_booking.sql](../../api/migrations/008_customer_booking.sql)|public_booking_rates|appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, appointments, shop_events, shop_events, shop_events|2|
|[009_notifications.sql](../../api/migrations/009_notifications.sql)|provider_notifications, provider_notification_revisions, notification_devices, notification_mock_deliveries||3|
|[010_home_read_indexes.sql](../../api/migrations/010_home_read_indexes.sql)|||2|
|[011_performance.sql](../../api/migrations/011_performance.sql)|||3|
|[012_money.sql](../../api/migrations/012_money.sql)|money_accounts, money_transfers, money_payments, money_lots, money_booking_lots, money_kyc, money_outgoing, sms_balances, sms_credit_entries|appointments, appointments, appointments, appointments, appointments, appointments, appointments|6|
|[013_campaigns.sql](../../api/migrations/013_campaigns.sql)|sms_permissions, sms_campaigns, sms_recipients||2|
|[014_money_precision.sql](../../api/migrations/014_money_precision.sql)||money_transfers, money_transfers|1|
|[015_gateway_credentials.sql](../../api/migrations/015_gateway_credentials.sql)|money_credentials||0|
|[016_partial_payouts.sql](../../api/migrations/016_partial_payouts.sql)||money_outgoing, money_outgoing, money_outgoing, money_outgoing|0|
|[017_campaign_submission_time.sql](../../api/migrations/017_campaign_submission_time.sql)||sms_recipients|0|
|[018_money_submission_control.sql](../../api/migrations/018_money_submission_control.sql)|money_submission_control, money_submission_changes||0|
|[019_tenant_sites.sql](../../api/migrations/019_tenant_sites.sql)||business_usernames, business_usernames, businesses, businesses, money_payments, money_payments|0|
|[020_client_private_notes.sql](../../api/migrations/020_client_private_notes.sql)||shop_clients|1|
|[021_plan_interest.sql](../../api/migrations/021_plan_interest.sql)|provider_plan_interest||0|
|[022_finance_v1.sql](../../api/migrations/022_finance_v1.sql)|money_gateway_quota, money_simulator|money_lots, money_lots, money_lots, money_payments, money_payments, money_outgoing, money_outgoing, money_kyc, money_kyc, money_kyc|3|
|[023_finance_reconciliation.sql](../../api/migrations/023_finance_reconciliation.sql)|money_statement_cursor, money_statement_items, money_statement_evidence||0|
|[024_refund_scan.sql](../../api/migrations/024_refund_scan.sql)|money_refund_scans||0|
|[025_sms_platform.sql](../../api/migrations/025_sms_platform.sql)|sms_controls, sms_notification_events, sms_notices, sms_contacts, sms_costs, sms_cost_adjustments, sms_panel_funding, sms_observations, sms_batches, sms_purchase_lots, sms_purchase_funding, sms_consumption, sms_blocks, sms_consent_audit|sms_recipients, sms_recipients, sms_recipients, sms_recipients, sms_recipients, sms_campaigns, sms_campaigns, sms_campaigns, sms_campaigns|2|
|[026_sms_authorization.sql](../../api/migrations/026_sms_authorization.sql)|sms_authorizations, sms_callback_hints|sms_controls, sms_controls, sms_campaigns|0|
|[027_sms_encrypted_drafts.sql](../../api/migrations/027_sms_encrypted_drafts.sql)|sms_http_slots, sms_panel_snapshots|sms_campaigns, sms_campaigns|0|
|[028_sms_event_actor.sql](../../api/migrations/028_sms_event_actor.sql)|||0|
|[029_sms_priority_reconciliation.sql](../../api/migrations/029_sms_priority_reconciliation.sql)|sms_outbox_totals, sms_tariff_observations|sms_controls, sms_controls|0|
|[030_sms_vendor_dates.sql](../../api/migrations/030_sms_vendor_dates.sql)||sms_costs, sms_costs|0|
|[031_sms_contact_address.sql](../../api/migrations/031_sms_contact_address.sql)|||0|
|[032_sms_daily_budget.sql](../../api/migrations/032_sms_daily_budget.sql)||sms_authorizations, sms_authorizations, sms_authorizations|0|
|[033_sms_identity_namespace.sql](../../api/migrations/033_sms_identity_namespace.sql)|sms_installation||0|
|[034_client_contacts.sql](../../api/migrations/034_client_contacts.sql)||shop_clients, shop_clients|1|
|[035_offers.sql](../../api/migrations/035_offers.sql)|offers, offer_services, offer_segments, offer_segment_members, offer_assignments, offer_redemptions, offer_events, offer_customer_preferences, offer_notifications, offer_template_settings, offer_controls||7|
|[036_admin.sql](../../api/migrations/036_admin.sql)|admin_staff, admin_challenges, admin_sessions, admin_cases, admin_case_events||8|
|[037_offers_entitlements.sql](../../api/migrations/037_offers_entitlements.sql)|offer_impressions|offer_redemptions, offer_customer_preferences, offer_customer_preferences, offer_customer_preferences|1|
|[038_admin_case_evidence.sql](../../api/migrations/038_admin_case_evidence.sql)||admin_case_events|0|
|[039_offer_contact_binding.sql](../../api/migrations/039_offer_contact_binding.sql)||offer_assignments, offer_redemptions|2|
|[040_offer_confirmation_guard.sql](../../api/migrations/040_offer_confirmation_guard.sql)|||0|
|[041_admin_credentials.sql](../../api/migrations/041_admin_credentials.sql)|admin_credentials, admin_login_attempts, admin_bootstrap|admin_staff, admin_staff, admin_challenges|2|
|[042_notification_delivery.sql](../../api/migrations/042_notification_delivery.sql)|customer_notifications, customer_notification_revisions, notification_receipts, notification_push_deliveries|notification_devices, notification_devices, notification_devices|2|
|[043_marketing_agent_role.sql](../../api/migrations/043_marketing_agent_role.sql)||admin_staff, admin_staff|0|
|[044_subscription_foundation.sql](../../api/migrations/044_subscription_foundation.sql)|subscription_catalogue_versions, subscription_offers, subscription_policy_versions, subscription_controls, subscription_orders, subscription_captures, subscription_first_sales, subscription_grants|subscription_catalogue_versions, subscription_catalogue_versions, subscription_offers, subscription_offers, subscription_policy_versions, subscription_policy_versions, subscription_controls, subscription_controls, subscription_orders, subscription_orders, subscription_captures, subscription_captures, subscription_first_sales, subscription_first_sales, subscription_grants, subscription_grants|3|
|[045_admin_activation.sql](../../api/migrations/045_admin_activation.sql)|marketing_agents, marketing_agent_businesses|admin_staff, admin_staff, marketing_agents, marketing_agents, marketing_agent_businesses, marketing_agent_businesses|1|
|[046_agent_commerce.sql](../../api/migrations/046_agent_commerce.sql)|marketing_referral_codes, marketing_referral_claims, marketing_commissions|providers, marketing_agents, marketing_referral_codes, marketing_referral_codes, money_payments, money_payments, marketing_referral_claims, marketing_referral_claims, money_kyc, money_kyc|0|
|[047_close_paid_basic_sales.sql](../../api/migrations/047_close_paid_basic_sales.sql)|||0|
|[048_launch_plan_catalogue.sql](../../api/migrations/048_launch_plan_catalogue.sql)||subscription_offers|0|
|[049_admin_pro_grants.sql](../../api/migrations/049_admin_pro_grants.sql)|||0|
|[050_admin_directory_indexes.sql](../../api/migrations/050_admin_directory_indexes.sql)|||2|
|[051_admin_audit_change_summary.sql](../../api/migrations/051_admin_audit_change_summary.sql)||audit_entries|0|
|[052_media_objects.sql](../../api/migrations/052_media_objects.sql)|shop_media_object_deletions|shop_media|3|
|[053_pro_commerce.sql](../../api/migrations/053_pro_commerce.sql)|subscription_checkout_attribution, subscription_account_first_sales, marketing_pro_commission_accruals|subscription_offers, subscription_offers, subscription_orders, marketing_referral_codes, subscription_checkout_attribution, subscription_checkout_attribution, subscription_account_first_sales, subscription_account_first_sales, marketing_pro_commission_accruals, marketing_pro_commission_accruals|2|
|[054_pro_sms_allowance.sql](../../api/migrations/054_pro_sms_allowance.sql)|sms_pro_allocations||1|
|[055_pro_site_entitlement.sql](../../api/migrations/055_pro_site_entitlement.sql)|||0|
|[056_booking_requests.sql](../../api/migrations/056_booking_requests.sql)|booking_requests, booking_request_proposals, booking_request_history||4|
|[057_service_portfolios.sql](../../api/migrations/057_service_portfolios.sql)|service_portfolios, service_portfolio_posts|shop_content, service_portfolios|1|
|[058_business_reviews.sql](../../api/migrations/058_business_reviews.sql)|business_reviews, business_review_audit, review_blocklist|business_reviews, review_blocklist|3|
|[059_review_threads.sql](../../api/migrations/059_review_threads.sql)|business_review_comments, business_review_replies, business_review_discussion_audit||3|
|[060_appointment_ratings.sql](../../api/migrations/060_appointment_ratings.sql)|appointment_ratings||0|
|[061_custom_booking_requests.sql](../../api/migrations/061_custom_booking_requests.sql)|booking_request_attachments|booking_requests|1|
|[062_realtime_review_notifications.sql](../../api/migrations/062_realtime_review_notifications.sql)|||0|
|[063_business_subdomains.sql](../../api/migrations/063_business_subdomains.sql)|business_hostnames, business_subdomains|business_hostnames, business_hostnames, business_subdomains, business_subdomains|0|
|[064_customer_favorites.sql](../../api/migrations/064_customer_favorites.sql)|customer_favorites|customer_favorites, customer_favorites|1|
|[065_private_business_pins.sql](../../api/migrations/065_private_business_pins.sql)|business_location_pins|business_location_pins, business_location_pins|0|
|[066_geo_candidate_scope.sql](../../api/migrations/066_geo_candidate_scope.sql)||businesses, business_location_pins|1|
|[067_geo_numeric_bounds.sql](../../api/migrations/067_geo_numeric_bounds.sql)|||1|
|[068_exact_card_intents.sql](../../api/migrations/068_exact_card_intents.sql)|exact_card_settlement_intents|money_payments, money_payments|0|
|[069_exact_card_review.sql](../../api/migrations/069_exact_card_review.sql)|exact_card_settlement_reviews||0|
|[070_private_tattoo_request_intake.sql](../../api/migrations/070_private_tattoo_request_intake.sql)|booking_request_staged_attachments|booking_requests|1|
|[071_private_tattoo_question_answers.sql](../../api/migrations/071_private_tattoo_question_answers.sql)||booking_requests|0|
|[072_media_previews.sql](../../api/migrations/072_media_previews.sql)||shop_media, booking_request_attachments, booking_request_staged_attachments|0|
|[073_shahkar.sql](../../api/migrations/073_shahkar.sql)||money_kyc|0|
|[074_business_type_expansion.sql](../../api/migrations/074_business_type_expansion.sql)||businesses|0|
|[075_business_type_guard.sql](../../api/migrations/075_business_type_guard.sql)|||0|
|[076_optional_appointment_price.sql](../../api/migrations/076_optional_appointment_price.sql)||appointments, appointments, appointments|0|
|[077_studio_forms.sql](../../api/migrations/077_studio_forms.sql)|studio_forms||0|
|[078_reminder_windows.sql](../../api/migrations/078_reminder_windows.sql)||sms_notification_events|1|
|[079_notice_renderer.sql](../../api/migrations/079_notice_renderer.sql)||sms_notices|0|

## Table references in production Go

Lexical references by package under api/internal or api root. Empty means no literal match. Verify dynamic queries and trigger-only writes separately.

|Table|Migration|Go packages|
|---|---|---|
|command_results|001|money, postgres|
|jobs|001|jobs, offers, postgres, shop, root|
|audit_entries|001|admin, money, postgres, sms|
|customers|002|root, admin, httpapi, identity, money, notify, offers, shop|
|providers|002|root, admin, identity, money, notify, shop|
|otp_challenges|002|identity|
|auth_sessions|002|identity, money, push, shop|
|auth_refresh_tokens|002|identity|
|businesses|003|root, admin, campaign, geodiscovery, httpapi, identity, media, money, offers, reviews, shop, subscription|
|locations|003|httpapi, identity, shop|
|practitioners|003|identity, offers, shop|
|shop_clients|003|campaign, notify, offers, shop|
|appointments|003|root, admin, httpapi, money, notify, offers, reviews, shop|
|shop_events|003|root, admin, shop|
|profile_views|004|shop|
|shop_media|005|httpapi, media, shop|
|shop_media_profile|005|media, shop|
|shop_content|005|media|
|business_usernames|007|admin, reviews, shop|
|public_booking_rates|008|shop|
|provider_notifications|009|push, shop|
|provider_notification_revisions|009|shop|
|notification_devices|009|push, shop|
|notification_mock_deliveries|009|shop|
|money_accounts|012|money|
|money_transfers|012|money, sms|
|money_payments|012|root, admin, httpapi, money, shop, sms|
|money_lots|012|money|
|money_booking_lots|012|money|
|money_kyc|012|admin, money, root|
|money_outgoing|012|root, admin, money|
|sms_balances|012|campaign|
|sms_credit_entries|012|campaign, money|
|sms_permissions|013|campaign, offers|
|sms_campaigns|013|campaign, sms|
|sms_recipients|013|campaign, money, sms|
|money_credentials|015|money, root|
|money_submission_control|018|money|
|money_submission_changes|018|money|
|provider_plan_interest|021|shop|
|money_gateway_quota|022|money|
|money_simulator|022|root, money|
|money_statement_cursor|023|money|
|money_statement_items|023|money|
|money_statement_evidence|023|money|
|money_refund_scans|024|money|
|sms_controls|025|campaign, sms|
|sms_notification_events|025|root, admin, campaign, notify, sms|
|sms_notices|025|root, admin, campaign, notify, sms|
|sms_contacts|025|campaign, notify, shop|
|sms_costs|025|sms|
|sms_cost_adjustments|025|sms|
|sms_panel_funding|025|sms|
|sms_observations|025|sms|
|sms_batches|025|campaign|
|sms_purchase_lots|025|money, sms|
|sms_purchase_funding|025|money, sms|
|sms_consumption|025|sms|
|sms_blocks|025|campaign, notify|
|sms_consent_audit|025||
|sms_authorizations|026|sms|
|sms_callback_hints|026|sms|
|sms_http_slots|027|sms|
|sms_panel_snapshots|027|sms|
|sms_outbox_totals|029|sms|
|sms_tariff_observations|029|sms|
|sms_installation|033||
|offers|035|admin, httpapi, money, offers, shop, subscription, root|
|offer_services|035|offers|
|offer_segments|035|offers|
|offer_segment_members|035|offers|
|offer_assignments|035|offers|
|offer_redemptions|035|offers|
|offer_events|035|admin, offers|
|offer_customer_preferences|035|offers|
|offer_notifications|035|offers|
|offer_template_settings|035|admin, httpapi, offers|
|offer_controls|035|offers|
|admin_staff|036|admin, money|
|admin_challenges|036|admin|
|admin_sessions|036|admin|
|admin_cases|036|admin|
|admin_case_events|036|admin|
|offer_impressions|037|offers|
|admin_credentials|041|admin|
|admin_login_attempts|041|admin|
|admin_bootstrap|041|admin|
|customer_notifications|042|push, shop|
|customer_notification_revisions|042|shop|
|notification_receipts|042|push, shop|
|notification_push_deliveries|042|push|
|subscription_catalogue_versions|044||
|subscription_offers|044|subscription|
|subscription_policy_versions|044|money, subscription|
|subscription_controls|044|subscription|
|subscription_orders|044|campaign, money, shop, subscription|
|subscription_captures|044|money, subscription|
|subscription_first_sales|044|money|
|subscription_grants|044|admin, campaign, money, shop, subscription|
|marketing_agents|045|admin, money|
|marketing_agent_businesses|045|admin, money|
|marketing_referral_codes|046|admin, money|
|marketing_referral_claims|046|money|
|marketing_commissions|046|money|
|shop_media_object_deletions|052|media|
|subscription_checkout_attribution|053|money|
|subscription_account_first_sales|053|money|
|marketing_pro_commission_accruals|053|money|
|sms_pro_allocations|054|campaign|
|booking_requests|056|httpapi, shop|
|booking_request_proposals|056|shop|
|booking_request_history|056|shop|
|service_portfolios|057|media|
|service_portfolio_posts|057|media|
|business_reviews|058|admin, reviews|
|business_review_audit|058|reviews|
|review_blocklist|058|admin, reviews|
|business_review_comments|059|reviews|
|business_review_replies|059|reviews|
|business_review_discussion_audit|059|reviews|
|appointment_ratings|060|reviews|
|booking_request_attachments|061|shop|
|business_hostnames|063||
|business_subdomains|063|root, admin, shop|
|customer_favorites|064|shop|
|business_location_pins|065|geodiscovery|
|exact_card_settlement_intents|068|money|
|exact_card_settlement_reviews|069|money|
|booking_request_staged_attachments|070||
|studio_forms|077|shop|
