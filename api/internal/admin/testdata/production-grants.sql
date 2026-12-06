-- Run as the schema owner after migrations and role creation. No ownership,
-- superuser, BYPASSRLS, role membership or schema CREATE is granted.
GRANT USAGE ON SCHEMA public TO vaghty_admin_runtime;
GRANT SELECT,INSERT,UPDATE ON admin_staff,admin_credentials,admin_bootstrap,admin_challenges,admin_sessions,admin_login_attempts,admin_cases,admin_case_events,command_results,marketing_agents,marketing_agent_businesses TO vaghty_admin_runtime;
GRANT SELECT,INSERT ON audit_entries TO vaghty_admin_runtime;
GRANT SELECT,INSERT,UPDATE ON providers,customers,businesses,locations,practitioners,business_usernames,shop_events TO vaghty_admin_runtime;
GRANT SELECT,UPDATE ON appointments TO vaghty_admin_runtime;
GRANT SELECT ON sms_notices,sms_notification_events,money_payments,money_outgoing,offers,offer_events,offer_controls,offer_template_settings TO vaghty_admin_runtime;
GRANT INSERT ON jobs TO vaghty_admin_runtime;
GRANT UPDATE ON offer_controls,offer_template_settings TO vaghty_admin_runtime;
GRANT INSERT ON offer_template_settings TO vaghty_admin_runtime;
GRANT USAGE,SELECT ON ALL SEQUENCES IN SCHEMA public TO vaghty_admin_runtime;
-- Canonical workspace-save triggers enqueue notifications and refresh read caches.
GRANT SELECT ON shop_clients,auth_sessions TO vaghty_admin_runtime;
GRANT SELECT,INSERT,UPDATE ON jobs,provider_notifications,provider_notification_revisions,customer_notifications,customer_notification_revisions,sms_notification_events TO vaghty_admin_runtime;
GRANT SELECT,INSERT,UPDATE ON marketing_referral_codes TO vaghty_admin_runtime;
GRANT SELECT ON marketing_referral_claims TO vaghty_admin_runtime;
-- A super-admin changing an agent's verified phone invalidates that wallet's KYC.
GRANT SELECT,UPDATE ON money_kyc TO vaghty_admin_runtime;
GRANT SELECT ON subscription_policy_versions TO vaghty_admin_runtime;
GRANT SELECT,INSERT ON subscription_grants TO vaghty_admin_runtime;
GRANT SELECT, INSERT, UPDATE (enabled,version) ON review_blocklist TO vaghty_admin_runtime;
GRANT SELECT (id,state,version), UPDATE (state,version,updated_at) ON business_reviews TO vaghty_admin_runtime;
-- Audited business detail projects only the selected current assignment.
GRANT SELECT (business_id,subdomain,enabled) ON business_subdomains TO vaghty_admin_runtime;
