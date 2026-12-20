# Route evidence and test assignments

Static expansion at 51105328. One row per explicit verb and pattern. Excludes fallbacks, implicit HEAD and static serving. Source links point to registrations, including loops. API and ADM refer to api/openapi.json and admin/docs/openapi.json. Response keys are declarations, not observed outcomes. Some admin operations live in the main spec. GAP means neither spec has that exact pair. Flags, role and deployment determine reachability. Verify in A01 before changing contracts.

For every row record enabled profile, handler, access policy, success fixture, rejection fixture, expected status/body/headers, persistence effects and trace in CI. R checks stable reads, cache isolation, pagination or conditional behavior where applicable. W checks invalid input, lost response and replay, concurrent state transitions and no side effects on denial. Treat external returns as transitions even on GET.

|Suite|Additional assertion|
|---|---|
|ID|Expired and rotated session, origin, role cookie scope, OTP throttling|
|ADM|Permission and row scope, step-up where required, redacted audit. Use auth fixtures for pre-session routes|
|OBJ|Public publication vs private ownership, type, byte limit, preview and cache policy|
|NT|Device binding, ack distinct from read, duplicate delivery|
|RT|Handshake, reconnect, role change and fallback in Realtime.md|
|EXT|Mode matrix, vendor reconciliation and duplicate callbacks, no real sends|
|BK|Two actors, stale version, overlapping slots, Tehran boundary, private detail isolation|
|PUB|Published fields only, brand host isolation, bounded query cost|
|OPS|Dependency failure, shutdown, no internal detail leak|
|OWN|Actor A/B isolation, account switch and cache freshness|

|Operation|Go registration|Spec / operation / response keys|Suite|
|---|---|---|---|
|DELETE /v1/customer/bookings/{id}/rating|[reviews L150](../../api/internal/httpapi/reviews.go#L150)|API deleteOwnBookingRating 200/default|BK W|
|DELETE /v1/customer/businesses/{username}/comments/{id}|[review_comments L106](../../api/internal/httpapi/review_comments.go#L106)|API deleteCustomerBusinessComment 200/default|OWN W|
|DELETE /v1/customer/businesses/{username}/comments/{id}/replies/{reply}|[review_threads L112](../../api/internal/httpapi/review_threads.go#L112)|API deleteCustomerReviewReply 200/default|OWN W|
|DELETE /v1/customer/businesses/{username}/review|[reviews L119](../../api/internal/httpapi/reviews.go#L119)|API withdrawOwnBusinessReview 200/default|OWN W|
|DELETE /v1/customer/notification-devices|[notifications L108](../../api/internal/httpapi/notifications.go#L108)|API deleteCustomerNotificationDevice 200/default|NT W|
|DELETE /v1/provider/clients/{id}|[shop L143](../../api/internal/httpapi/shop.go#L143)|API archiveClient 200/default|OWN W|
|DELETE /v1/provider/comments/{id}/replies/{reply}|[review_threads L112](../../api/internal/httpapi/review_threads.go#L112)|API deleteProviderReviewReply 200/default|OWN W|
|DELETE /v1/provider/content/{id}|[media L110](../../api/internal/httpapi/media.go#L110)|API deleteContent 200/default|OBJ W|
|DELETE /v1/provider/notification-devices|[notifications L108](../../api/internal/httpapi/notifications.go#L108)|API deleteProviderNotificationDevice 200/default|NT W|
|DELETE /v1/provider/offers/{id}/assignments/{assignment}|[offers L157](../../api/internal/httpapi/offers.go#L157)|API revokeOfferAssignment 200/default|OWN W|
|GET /v1/admin/activity|[admin L360](../../api/internal/httpapi/admin.go#L360)|GAP|ADM R|
|GET /v1/admin/agent/overview|[admin_manage L90](../../api/internal/httpapi/admin_manage.go#L90)|ADM ownAgentOverview 200/401/403/409|ADM R|
|GET /v1/admin/agent/referrals|[admin_agent_commerce L10](../../api/internal/httpapi/admin_agent_commerce.go#L10)|ADM getAgentReferrals 200/400/401/403/409/503|ADM R|
|GET /v1/admin/agent/wallet|[admin_agent_commerce L32](../../api/internal/httpapi/admin_agent_commerce.go#L32)|ADM getAgentWallet 200/400/401/403/409/503|ADM R|
|GET /v1/admin/agents|[admin_manage L70](../../api/internal/httpapi/admin_manage.go#L70)|ADM listMarketingAgents 200/401/403/409|ADM R|
|GET /v1/admin/audit|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListAudit 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/bookings|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListBooking 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/bookings/{id}|[admin L388](../../api/internal/httpapi/admin.go#L388)|ADM adminGetBooking 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/businesses|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListBusiness 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/businesses/{id}|[admin L388](../../api/internal/httpapi/admin.go#L388)|ADM adminGetBusiness 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/businesses/{id}/subscriptions|[admin_manage L27](../../api/internal/httpapi/admin_manage.go#L27)|GAP|ADM R|
|GET /v1/admin/businesses/{id}/workspace|[admin_manage L98](../../api/internal/httpapi/admin_manage.go#L98)|ADM adminBusinessWorkspace 200/401/403/409|ADM R|
|GET /v1/admin/cases|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListCase 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/cases/{id}|[admin L388](../../api/internal/httpapi/admin.go#L388)|ADM adminGetCase 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/customers|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListCustomer 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/customers/{id}|[admin L388](../../api/internal/httpapi/admin.go#L388)|ADM adminGetCustomer 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/management/stats|[admin_manage L47](../../api/internal/httpapi/admin_manage.go#L47)|ADM adminManagementStats 200/401/403/409|ADM R|
|GET /v1/admin/monitoring/overview|[admin L189](../../api/internal/httpapi/admin.go#L189)|GAP|ADM R|
|GET /v1/admin/notifications|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListNotification 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/offers/configuration|[admin_offers L18](../../api/internal/httpapi/admin_offers.go#L18)|API offerAdminConfiguration 200/default|ADM R|
|GET /v1/admin/offers/{id}|[admin_offers L10](../../api/internal/httpapi/admin_offers.go#L10)|API offerAdminInspect 200/default|ADM R|
|GET /v1/admin/outgoing|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListOutgoing 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/overview|[admin L336](../../api/internal/httpapi/admin.go#L336)|ADM adminOverview 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/policies|[admin L352](../../api/internal/httpapi/admin.go#L352)|ADM adminPolicy 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/reviews/blocklist|[reviews L169](../../api/internal/httpapi/reviews.go#L169)|ADM adminReviewBlocklist 200/default|ADM R|
|GET /v1/admin/reviews/{id}|[reviews L202](../../api/internal/httpapi/reviews.go#L202)|ADM adminReviewForModeration 200/default|ADM R|
|GET /v1/admin/search|[admin L344](../../api/internal/httpapi/admin.go#L344)|ADM adminSearch 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/session|[admin L300](../../api/internal/httpapi/admin.go#L300)|ADM adminSession 200/400/401/403/404/409/429/503|ID R|
|GET /v1/admin/staff|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListStaff 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/admin/system|[admin L197](../../api/internal/httpapi/admin.go#L197)|GAP|ADM R|
|GET /v1/admin/transactions|[admin L360](../../api/internal/httpapi/admin.go#L360)|ADM adminListTransaction 200/400/401/403/404/409/429/503|ADM R|
|GET /v1/customer/booking-requests|[booking_requests L46](../../api/internal/httpapi/booking_requests.go#L46)|API listCustomerBookingRequests 200/default|BK R|
|GET /v1/customer/booking-requests/{id}|[booking_requests L63](../../api/internal/httpapi/booking_requests.go#L63)|API getCustomerBookingRequest 200/default|BK R|
|GET /v1/customer/booking-requests/{id}/attachments/{file}|[booking_requests L72](../../api/internal/httpapi/booking_requests.go#L72)|API getCustomerBookingRequestAttachment 200/206/416/default|OBJ R|
|GET /v1/customer/booking-requests/{id}/slots|[booking_requests L96](../../api/internal/httpapi/booking_requests.go#L96)|API listCustomerCustomBookingRequestSlots 200/default|BK R|
|GET /v1/customer/bookings|[money L175](../../api/internal/httpapi/money.go#L175)|API getV1CustomerBookings 200/400/401/409/503|BK R|
|GET /v1/customer/bookings/{id}|[booking L95](../../api/internal/httpapi/booking.go#L95)|API getCustomerBooking 200/default|BK R|
|GET /v1/customer/bookings/{id}/calendar.ics|[booking_details L11](../../api/internal/httpapi/booking_details.go#L11)|API downloadCustomerBookingCalendar 200/default|BK R|
|GET /v1/customer/bookings/{id}/details|[booking_details L11](../../api/internal/httpapi/booking_details.go#L11)|API getCustomerPrivateBookingDetails 200/default|BK R|
|GET /v1/customer/bookings/{id}/money|[money L182](../../api/internal/httpapi/money.go#L182)|API getV1CustomerBookingsIdMoney 200/400/401/409/503|BK R|
|GET /v1/customer/bookings/{id}/rating|[reviews L141](../../api/internal/httpapi/reviews.go#L141)|API getOwnBookingRating 200/default|BK R|
|GET /v1/customer/businesses/{username}/comments|[review_comments L103](../../api/internal/httpapi/review_comments.go#L103)|API listCustomerBusinessComments 200/default|OWN R|
|GET /v1/customer/businesses/{username}/comments/{id}/replies|[review_threads L109](../../api/internal/httpapi/review_threads.go#L109)|API listCustomerReviewReplies 200/default|OWN R|
|GET /v1/customer/businesses/{username}/review|[reviews L105](../../api/internal/httpapi/reviews.go#L105)|API getOwnBusinessReview 200/default|OWN R|
|GET /v1/customer/favorites|[favorites L43](../../api/internal/httpapi/favorites.go#L43)|API listCustomerFavorites 200/default|OWN R|
|GET /v1/customer/favorites/{businessID}|[favorites L56](../../api/internal/httpapi/favorites.go#L56)|API getCustomerFavorite 200/default|OWN R|
|GET /v1/customer/notification-devices|[notifications L89](../../api/internal/httpapi/notifications.go#L89)|API listCustomerNotificationDevices 200/default|NT R|
|GET /v1/customer/notifications|[notifications L45](../../api/internal/httpapi/notifications.go#L45)|API listCustomerNotifications 200/default|NT R|
|GET /v1/customer/notifications/stream|[notifications L131](../../api/internal/httpapi/notifications.go#L131)|API streamCustomerNotifications 101/200/default|RT R|
|GET /v1/customer/offers|[offers L221](../../api/internal/httpapi/offers.go#L221)|API myOffers 200/default|OWN R|
|GET /v1/customer/payments/{id}|[money L158](../../api/internal/httpapi/money.go#L158)|API getV1CustomerPaymentsId 200/400/401/409/503|EXT R|
|GET /v1/customer/profile|[auth L118](../../api/internal/httpapi/auth.go#L118)|API customer_get_profile 200/400/401/403/409/412/415/428/429/500/503|OWN R|
|GET /v1/customer/wallet|[money L119](../../api/internal/httpapi/money.go#L119)|API getV1CustomerWallet 200/400/401/409/503|EXT R|
|GET /v1/health|[main L308](../../api/main.go#L308)|API health 200|OPS R|
|GET /v1/payments/return|[money L253](../../api/internal/httpapi/money.go#L253)|API getV1PaymentsReturn 303|EXT R|
|GET /v1/provider/appointments|[shop L173](../../api/internal/httpapi/shop.go#L173)|API listProviderAppointments 200/default|BK R|
|GET /v1/provider/appointments/{id}/sms|[money L354](../../api/internal/httpapi/money.go#L354)|API providerAppointmentSMS 200|EXT R|
|GET /v1/provider/booking-requests|[booking_requests L46](../../api/internal/httpapi/booking_requests.go#L46)|API listProviderBookingRequests 200/default|BK R|
|GET /v1/provider/booking-requests/{id}|[booking_requests L63](../../api/internal/httpapi/booking_requests.go#L63)|API getProviderBookingRequest 200/default|BK R|
|GET /v1/provider/booking-requests/{id}/attachments/{file}|[booking_requests L72](../../api/internal/httpapi/booking_requests.go#L72)|API getProviderBookingRequestAttachment 200/206/416/default|OBJ R|
|GET /v1/provider/bookings/{id}/calendar.ics|[booking_details L11](../../api/internal/httpapi/booking_details.go#L11)|API downloadProviderBookingCalendar 200/default|BK R|
|GET /v1/provider/bookings/{id}/details|[booking_details L11](../../api/internal/httpapi/booking_details.go#L11)|API getProviderPrivateBookingDetails 200/default|BK R|
|GET /v1/provider/calendar|[shop L169](../../api/internal/httpapi/shop.go#L169)|API getCalendar 200/default|BK R|
|GET /v1/provider/calendar/range|[shop L161](../../api/internal/httpapi/shop.go#L161)|API providerCalendarRange 200/default|BK R|
|GET /v1/provider/campaigns|[money L283](../../api/internal/httpapi/money.go#L283)|API getV1ProviderCampaigns 200/400/401/409/503|EXT R|
|GET /v1/provider/campaigns/audience|[money L287](../../api/internal/httpapi/money.go#L287)|API getV1ProviderCampaignsAudience 200/400/401/409/503|EXT R|
|GET /v1/provider/campaigns/{id}/estimate|[money L312](../../api/internal/httpapi/money.go#L312)|API getV1ProviderCampaignsIdEstimate 200/400/401/409/503|EXT R|
|GET /v1/provider/campaigns/{id}/recipients|[money L328](../../api/internal/httpapi/money.go#L328)|API providerCampaignRecipients 200|EXT R|
|GET /v1/provider/capabilities|[subscription L32](../../api/internal/httpapi/subscription.go#L32)|API observeProviderCapabilities 200/default|OWN R|
|GET /v1/provider/clients|[shop L117](../../api/internal/httpapi/shop.go#L117)|API getClients 200/default|OWN R|
|GET /v1/provider/clients/{id}|[client_reports L32](../../api/internal/httpapi/client_reports.go#L32)|API getClientDetail 200/default|OWN R|
|GET /v1/provider/clients/{id}/appointments|[client_reports L98](../../api/internal/httpapi/client_reports.go#L98)|API getClientAppointments 200/default|BK R|
|GET /v1/provider/clients/{id}/offers|[offers L187](../../api/internal/httpapi/offers.go#L187)|API clientOffers 200/default|OWN R|
|GET /v1/provider/comments|[review_comments L107](../../api/internal/httpapi/review_comments.go#L107)|API listProviderBusinessComments 200/default|OWN R|
|GET /v1/provider/comments/{id}/replies|[review_threads L109](../../api/internal/httpapi/review_threads.go#L109)|API listProviderReviewReplies 200/default|OWN R|
|GET /v1/provider/content|[media L93](../../api/internal/httpapi/media.go#L93)|API getContent 200/default|OBJ R|
|GET /v1/provider/home|[shop L151](../../api/internal/httpapi/shop.go#L151)|API getProviderHome 200/default|OWN R|
|GET /v1/provider/media/{id}|[media L62](../../api/internal/httpapi/media.go#L62)|API getPrivateImage 200/206/416/default|OBJ R|
|GET /v1/provider/notification-devices|[notifications L89](../../api/internal/httpapi/notifications.go#L89)|API listProviderNotificationDevices 200/default|NT R|
|GET /v1/provider/notifications|[notifications L45](../../api/internal/httpapi/notifications.go#L45)|API listProviderNotifications 200/default|NT R|
|GET /v1/provider/notifications/stream|[notifications L131](../../api/internal/httpapi/notifications.go#L131)|API streamProviderNotifications 101/200/default|RT R|
|GET /v1/provider/offer-audience|[offers L169](../../api/internal/httpapi/offers.go#L169)|API offerAudience 200/default|OWN R|
|GET /v1/provider/offer-segments|[offers L175](../../api/internal/httpapi/offers.go#L175)|API offerSegments 200/default|OWN R|
|GET /v1/provider/offers|[offers L97](../../api/internal/httpapi/offers.go#L97)|API listOffers 200/default|OWN R|
|GET /v1/provider/offers/templates|[offers L49](../../api/internal/httpapi/offers.go#L49)|API offerTemplates 200/default|OWN R|
|GET /v1/provider/offers/{id}|[offers L109](../../api/internal/httpapi/offers.go#L109)|API getOffer 200/default|OWN R|
|GET /v1/provider/offers/{id}/assignments|[offers L153](../../api/internal/httpapi/offers.go#L153)|API offerAssignments 200/default|OWN R|
|GET /v1/provider/offers/{id}/performance|[offers L165](../../api/internal/httpapi/offers.go#L165)|API offerPerformance 200/default|OWN R|
|GET /v1/provider/offers/{id}/redemptions|[offers L161](../../api/internal/httpapi/offers.go#L161)|API offerRedemptions 200/default|OWN R|
|GET /v1/provider/payments/{id}|[money L158](../../api/internal/httpapi/money.go#L158)|API getV1ProviderPaymentsId 200/400/401/409/503|EXT R|
|GET /v1/provider/plan-interest|[plan_interest L29](../../api/internal/httpapi/plan_interest.go#L29)|API getPlanInterest 200/default|OWN R|
|GET /v1/provider/profile|[auth L118](../../api/internal/httpapi/auth.go#L118)|API provider_get_profile 200/400/401/403/409/412/415/428/429/500/503|OWN R|
|GET /v1/provider/reports|[client_reports L110](../../api/internal/httpapi/client_reports.go#L110)|API getBusinessReport 200/default|OWN R|
|GET /v1/provider/service-portfolios/{id}|[media L123](../../api/internal/httpapi/media.go#L123)|API getProviderServicePortfolio 200/default|OWN R|
|GET /v1/provider/sms/contact|[money L340](../../api/internal/httpapi/money.go#L340)|API providerSMSContact 200|EXT R|
|GET /v1/provider/sms/credits|[money L336](../../api/internal/httpapi/money.go#L336)|API providerSMSCredits 200|EXT R|
|GET /v1/provider/stats|[shop L230](../../api/internal/httpapi/shop.go#L230)|API getDailyStats 200/default|OWN R|
|GET /v1/provider/subscription|[subscription L16](../../api/internal/httpapi/subscription.go#L16)|API getProviderSubscription 200/default|EXT R|
|GET /v1/provider/subscription/offers|[money L91](../../api/internal/httpapi/money.go#L91)|API getProviderSubscriptionOffers 200/401|EXT R|
|GET /v1/provider/wallet|[money L119](../../api/internal/httpapi/money.go#L119)|API getV1ProviderWallet 200/400/401/409/503|EXT R|
|GET /v1/provider/workspace|[shop L98](../../api/internal/httpapi/shop.go#L98)|API getWorkspace 200/default|OWN R|
|GET /v1/provider/workspace/subdomain|[subdomain L15](../../api/internal/httpapi/subdomain.go#L15)|API getProviderSubdomain 200/default|OWN R|
|GET /v1/provider/workspace/subdomain/availability|[subdomain L23](../../api/internal/httpapi/subdomain.go#L23)|API checkProviderSubdomain 200/default|BK R|
|GET /v1/public/business|[shop L243](../../api/internal/httpapi/shop.go#L243)|API getPublicBusiness 200/default|PUB R|
|GET /v1/public/businesses|[shop L250](../../api/internal/httpapi/shop.go#L250)|API discoverBusinesses 200/default|PUB R|
|GET /v1/public/businesses/{username}|[booking L48](../../api/internal/httpapi/booking.go#L48)|API getBusinessByUsername 200/default|PUB R|
|GET /v1/public/businesses/{username}/availability|[booking L55](../../api/internal/httpapi/booking.go#L55)|API getBookingAvailability 200/default|BK R|
|GET /v1/public/businesses/{username}/calendar|[shop L165](../../api/internal/httpapi/shop.go#L165)|API publicCalendarRange 200/default|BK R|
|GET /v1/public/businesses/{username}/comments|[review_comments L32](../../api/internal/httpapi/review_comments.go#L32)|API listPublicBusinessComments 200/default|PUB R|
|GET /v1/public/businesses/{username}/comments/{id}/replies|[review_threads L39](../../api/internal/httpapi/review_threads.go#L39)|API listPublicReviewReplies 200/default|PUB R|
|GET /v1/public/businesses/{username}/offers|[offers L208](../../api/internal/httpapi/offers.go#L208)|API publicOffers 200/default|PUB R|
|GET /v1/public/businesses/{username}/reviews|[reviews L78](../../api/internal/httpapi/reviews.go#L78)|API listPublicBusinessReviews 200/default|PUB R|
|GET /v1/public/content|[media L158](../../api/internal/httpapi/media.go#L158)|API getPublicContent 200/default|OBJ R|
|GET /v1/public/media/{id}|[media L157](../../api/internal/httpapi/media.go#L157)|API getPublicImage 200/206/416/default|OBJ R|
|GET /v1/public/plans|[plans L17](../../api/internal/httpapi/plans.go#L17)|API getPublicPlans 200|PUB R|
|GET /v1/public/plans/referral|[plans L37](../../api/internal/httpapi/plans.go#L37)|API validateProReferral 200/503|PUB R|
|GET /v1/ready|[main L311](../../api/main.go#L311)|API ready 200/503|OPS R|
|PATCH /v1/admin/businesses/{id}/profile|[admin_manage L11](../../api/internal/httpapi/admin_manage.go#L11)|GAP|ADM W|
|PATCH /v1/customer/businesses/{username}/comments/{id}|[review_comments L105](../../api/internal/httpapi/review_comments.go#L105)|API editCustomerBusinessComment 200/default|OWN W|
|PATCH /v1/customer/businesses/{username}/comments/{id}/replies/{reply}|[review_threads L111](../../api/internal/httpapi/review_threads.go#L111)|API editCustomerReviewReply 200/default|OWN W|
|PATCH /v1/customer/profile|[auth L132](../../api/internal/httpapi/auth.go#L132)|API customer_patch_profile 200/400/401/403/409/412/415/428/429/500/503|OWN W|
|PATCH /v1/provider/appointments/{id}|[shop L218](../../api/internal/httpapi/shop.go#L218)|API progressAppointment 200/default|BK W|
|PATCH /v1/provider/appointments/{id}/time|[shop L206](../../api/internal/httpapi/shop.go#L206)|API moveManualAppointment 200/default|BK W|
|PATCH /v1/provider/clients/{id}/contact|[client_reports L52](../../api/internal/httpapi/client_reports.go#L52)|API saveClientContact 200/default|OWN W|
|PATCH /v1/provider/clients/{id}/note|[client_reports L76](../../api/internal/httpapi/client_reports.go#L76)|API saveClientNote 200/default|OWN W|
|PATCH /v1/provider/comments/{id}/replies/{reply}|[review_threads L111](../../api/internal/httpapi/review_threads.go#L111)|API editProviderReviewReply 200/default|OWN W|
|PATCH /v1/provider/content/{id}|[media L110](../../api/internal/httpapi/media.go#L110)|API editContent 200/default|OBJ W|
|PATCH /v1/provider/profile|[auth L132](../../api/internal/httpapi/auth.go#L132)|API provider_patch_profile 200/400/401/403/409/412/415/428/429/500/503|OWN W|
|PATCH /v1/provider/service-portfolios/{id}|[media L131](../../api/internal/httpapi/media.go#L131)|API editProviderServicePortfolio 200/default|OWN W|
|PATCH /v1/provider/workspace/subdomain|[subdomain L45](../../api/internal/httpapi/subdomain.go#L45)|API toggleProviderSubdomain 200/default|OWN W|
|PATCH /v1/provider/workspace/username|[shop L84](../../api/internal/httpapi/shop.go#L84)|API updateBusinessUsername 200/default|OWN W|
|POST /v1/admin/agent/identity|[admin_agent_commerce L45](../../api/internal/httpapi/admin_agent_commerce.go#L45)|ADM postAgentIdentity 200/400/401/403/409/503|ADM W|
|POST /v1/admin/agent/referrals|[admin_agent_commerce L18](../../api/internal/httpapi/admin_agent_commerce.go#L18)|ADM postAgentReferrals 200/400/401/403/409/503|ADM W|
|POST /v1/admin/agent/withdraw|[admin_agent_commerce L62](../../api/internal/httpapi/admin_agent_commerce.go#L62)|ADM postAgentWithdraw 200/400/401/403/409/503|ADM W|
|POST /v1/admin/agents|[admin_manage L78](../../api/internal/httpapi/admin_manage.go#L78)|ADM manageMarketingAgent 200/401/403/409|ADM W|
|POST /v1/admin/auth/activity|[admin L307](../../api/internal/httpapi/admin.go#L307)|ADM adminActivity 200/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/auth/logout|[admin L314](../../api/internal/httpapi/admin.go#L314)|ADM adminLogout 200/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/auth/otp/request|[admin L234](../../api/internal/httpapi/admin.go#L234)|ADM adminRequestOtp 201/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/auth/otp/verify|[admin L253](../../api/internal/httpapi/admin.go#L253)|ADM adminVerifyOtp 200/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/auth/password/change|[admin_manage L56](../../api/internal/httpapi/admin_manage.go#L56)|ADM changeOwnPassword 200/401/403/409|ID W|
|POST /v1/admin/auth/password/verify|[admin L209](../../api/internal/httpapi/admin.go#L209)|GAP|ID W|
|POST /v1/admin/auth/step-up|[admin L323](../../api/internal/httpapi/admin.go#L323)|ADM adminStepUp 200/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/auth/totp/verify|[admin L272](../../api/internal/httpapi/admin.go#L272)|ADM adminVerifyTotp 200/400/401/403/404/409/429/503|ID W|
|POST /v1/admin/businesses/manage|[admin_manage L106](../../api/internal/httpapi/admin_manage.go#L106)|ADM adminManageBusiness 200/401/403/409|ADM W|
|POST /v1/admin/businesses/{id}/pro-grants|[admin_manage L35](../../api/internal/httpapi/admin_manage.go#L35)|GAP|ADM W|
|POST /v1/admin/cases|[admin L400](../../api/internal/httpapi/admin.go#L400)|ADM adminCreateCase 200/400/401/403/404/409/429/503|ADM W|
|POST /v1/admin/cases/{id}/actions|[admin L412](../../api/internal/httpapi/admin.go#L412)|ADM adminCaseAction 200/400/401/403/404/409/429/503|ADM W|
|POST /v1/admin/customers/manage|[admin_manage L118](../../api/internal/httpapi/admin_manage.go#L118)|ADM adminManageCustomer 200/401/403/409|ADM W|
|POST /v1/admin/offers/controls|[admin_offers L26](../../api/internal/httpapi/admin_offers.go#L26)|API offerAdminControl 200/default|ADM W|
|POST /v1/admin/reviews/blocklist|[reviews L177](../../api/internal/httpapi/reviews.go#L177)|ADM adminChangeReviewBlockRule 200/default|ADM W|
|POST /v1/admin/reviews/{id}/hide|[reviews L210](../../api/internal/httpapi/reviews.go#L210)|ADM adminHideReview 200/default|ADM W|
|POST /v1/admin/staff/{id}/revoke|[admin L428](../../api/internal/httpapi/admin.go#L428)|ADM adminRevokeStaff 200/400/401/403/404/409/429/503|ADM W|
|POST /v1/customer/auth/logout|[auth L109](../../api/internal/httpapi/auth.go#L109)|API customer_post_auth_logout 204/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/customer/auth/otp/request|[auth L60](../../api/internal/httpapi/auth.go#L60)|API customer_post_auth_otp_request 201/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/customer/auth/otp/verify|[auth L74](../../api/internal/httpapi/auth.go#L74)|API customer_post_auth_otp_verify 200/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/customer/auth/refresh|[auth L95](../../api/internal/httpapi/auth.go#L95)|API customer_post_auth_refresh 200/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/customer/booking-requests|[booking_requests L150](../../api/internal/httpapi/booking_requests.go#L150)|API createCustomerBookingRequest 200/default|BK W|
|POST /v1/customer/booking-requests/custom|[booking_requests L112](../../api/internal/httpapi/booking_requests.go#L112)|API createCustomerCustomBookingRequest 200/default|BK W|
|POST /v1/customer/booking-requests/{id}/respond|[booking_requests L86](../../api/internal/httpapi/booking_requests.go#L86)|API respondCustomerBookingRequest 200/default|BK W|
|POST /v1/customer/bookings|[booking L81](../../api/internal/httpapi/booking.go#L81)|API createCustomerBooking 200/default|BK W|
|POST /v1/customer/bookings/{id}/cancel|[money L194](../../api/internal/httpapi/money.go#L194)|API postV1CustomerBookingsIdCancel 200/400/401/409/503|BK W|
|POST /v1/customer/bookings/{id}/confirm|[booking L99](../../api/internal/httpapi/booking.go#L99)|API confirmCustomerBooking 200/default|BK W|
|POST /v1/customer/bookings/{id}/fund|[money L186](../../api/internal/httpapi/money.go#L186)|API postV1CustomerBookingsIdFund 200/400/401/409/503|EXT W|
|POST /v1/customer/businesses/{username}/comments|[review_comments L104](../../api/internal/httpapi/review_comments.go#L104)|API createCustomerBusinessComment 200/default|OWN W|
|POST /v1/customer/businesses/{username}/comments/{id}/replies|[review_threads L110](../../api/internal/httpapi/review_threads.go#L110)|API createCustomerReviewReply 200/default|OWN W|
|POST /v1/customer/businesses/{username}/quote|[offers L255](../../api/internal/httpapi/offers.go#L255)|API customerOfferQuote 200/default|BK W|
|POST /v1/customer/notification-devices|[notifications L97](../../api/internal/httpapi/notifications.go#L97)|API registerCustomerNotificationDevice 200/default|NT W|
|POST /v1/customer/notifications/ack|[notifications L82](../../api/internal/httpapi/notifications.go#L82)|API acknowledgeCustomerNotifications 200/default|NT W|
|POST /v1/customer/notifications/read|[notifications L67](../../api/internal/httpapi/notifications.go#L67)|API readCustomerNotifications 200/default|NT W|
|POST /v1/customer/offers/read|[offers L241](../../api/internal/httpapi/offers.go#L241)|API readOfferNotices 200/default|OWN W|
|POST /v1/customer/offers/{id}/view|[offers L251](../../api/internal/httpapi/offers.go#L251)|API viewOffer 200/default|OWN W|
|POST /v1/customer/payments|[money L123](../../api/internal/httpapi/money.go#L123)|API postV1CustomerPayments 200/400/401/409/503|EXT W|
|POST /v1/customer/payments/{id}/simulate|[money L131](../../api/internal/httpapi/money.go#L131)|API customerSimulatePayment 200/400/401/409/503|EXT W|
|POST /v1/customer/wallet/outgoing/{id}/cancel|[money L115](../../api/internal/httpapi/money.go#L115)|API customerCancelOutgoing 200/400/401/409/503|EXT W|
|POST /v1/customer/wallet/refunds|[money L164](../../api/internal/httpapi/money.go#L164)|API postV1CustomerWalletRefunds 200/400/401/409/503|EXT W|
|POST /v1/integrations/sms/status|[money L358](../../api/internal/httpapi/money.go#L358)|API kavenegarStatusHint 202|EXT W|
|POST /v1/provider/appointments|[shop L190](../../api/internal/httpapi/shop.go#L190)|API createManualAppointment 200/default|BK W|
|POST /v1/provider/appointments/{id}/cancel|[shop L198](../../api/internal/httpapi/shop.go#L198)|API cancelManualAppointment 200/default|BK W|
|POST /v1/provider/appointments/{id}/cash|[money L239](../../api/internal/httpapi/money.go#L239)|API postV1ProviderAppointmentsIdCash 200/400/401/409/503|BK W|
|POST /v1/provider/appointments/{id}/settlement-request|[money L235](../../api/internal/httpapi/money.go#L235)|API postV1ProviderAppointmentsIdSettlement_Request 200/400/401/409/503|BK W|
|POST /v1/provider/auth/logout|[auth L109](../../api/internal/httpapi/auth.go#L109)|API provider_post_auth_logout 204/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/provider/auth/otp/request|[auth L60](../../api/internal/httpapi/auth.go#L60)|API provider_post_auth_otp_request 201/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/provider/auth/otp/verify|[auth L74](../../api/internal/httpapi/auth.go#L74)|API provider_post_auth_otp_verify 200/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/provider/auth/refresh|[auth L95](../../api/internal/httpapi/auth.go#L95)|API provider_post_auth_refresh 200/400/401/403/409/412/415/428/429/500/503|ID W|
|POST /v1/provider/avatar|[media L143](../../api/internal/httpapi/media.go#L143)|API setAvatar 200/default|OWN W|
|POST /v1/provider/booking-requests/{id}/respond|[booking_requests L86](../../api/internal/httpapi/booking_requests.go#L86)|API respondProviderBookingRequest 200/default|BK W|
|POST /v1/provider/campaigns|[money L303](../../api/internal/httpapi/money.go#L303)|API postV1ProviderCampaigns 200/400/401/409/503|EXT W|
|POST /v1/provider/campaigns/{id}|[money L303](../../api/internal/httpapi/money.go#L303)|API postV1ProviderCampaignsId 200/400/401/409/503|EXT W|
|POST /v1/provider/campaigns/{id}/cancel|[money L332](../../api/internal/httpapi/money.go#L332)|API providerCampaignCancel 200|EXT W|
|POST /v1/provider/campaigns/{id}/send|[money L316](../../api/internal/httpapi/money.go#L316)|API postV1ProviderCampaignsIdSend 200/400/401/409/503|EXT W|
|POST /v1/provider/clients|[shop L128](../../api/internal/httpapi/shop.go#L128)|API saveClient 200/default|OWN W|
|POST /v1/provider/clients/import|[client_reports L40](../../api/internal/httpapi/client_reports.go#L40)|API importClients 200/default|OWN W|
|POST /v1/provider/clients/{id}/sms-consent|[money L291](../../api/internal/httpapi/money.go#L291)|API postV1ProviderClientsIdSms_Consent 200/400/401/409/503|EXT W|
|POST /v1/provider/comments/{id}/hide|[review_comments L108](../../api/internal/httpapi/review_comments.go#L108)|API hideProviderBusinessComment 200/default|OWN W|
|POST /v1/provider/comments/{id}/replies|[review_threads L110](../../api/internal/httpapi/review_threads.go#L110)|API createProviderReviewReply 200/default|OWN W|
|POST /v1/provider/comments/{id}/replies/{reply}/hide|[review_threads L114](../../api/internal/httpapi/review_threads.go#L114)|API hideProviderReviewReply 200/default|OWN W|
|POST /v1/provider/content|[media L101](../../api/internal/httpapi/media.go#L101)|API createContent 200/default|OBJ W|
|POST /v1/provider/enrollment|[shop L67](../../api/internal/httpapi/shop.go#L67)|API enrollProviderBusiness 200/400/401/409/503|OWN W|
|POST /v1/provider/kyc|[money L209](../../api/internal/httpapi/money.go#L209)|API postV1ProviderKyc 200/400/401/409/503|OWN W|
|POST /v1/provider/media|[media L63](../../api/internal/httpapi/media.go#L63)|API uploadMedia 200/default|OBJ W|
|POST /v1/provider/notification-devices|[notifications L97](../../api/internal/httpapi/notifications.go#L97)|API registerProviderNotificationDevice 200/default|NT W|
|POST /v1/provider/notifications/ack|[notifications L82](../../api/internal/httpapi/notifications.go#L82)|API acknowledgeProviderNotifications 200/default|NT W|
|POST /v1/provider/notifications/read|[notifications L67](../../api/internal/httpapi/notifications.go#L67)|API readProviderNotifications 200/default|NT W|
|POST /v1/provider/notifications/test|[notifications L122](../../api/internal/httpapi/notifications.go#L122)|API testProviderNotification 201/default|NT W|
|POST /v1/provider/offer-segments|[offers L179](../../api/internal/httpapi/offers.go#L179)|API saveOfferSegment 200/default|OWN W|
|POST /v1/provider/offers|[offers L101](../../api/internal/httpapi/offers.go#L101)|API createOffer 200/default|OWN W|
|POST /v1/provider/offers/preview|[offers L192](../../api/internal/httpapi/offers.go#L192)|API previewOffers 200/default|OWN W|
|POST /v1/provider/offers/{id}/actions|[offers L125](../../api/internal/httpapi/offers.go#L125)|API offerAction 200/default|OWN W|
|POST /v1/provider/offers/{id}/assignments|[offers L139](../../api/internal/httpapi/offers.go#L139)|API assignOffer 200/default|OWN W|
|POST /v1/provider/payments|[money L123](../../api/internal/httpapi/money.go#L123)|API postV1ProviderPayments 200/400/401/409/503|EXT W|
|POST /v1/provider/payments/{id}/simulate|[money L131](../../api/internal/httpapi/money.go#L131)|API providerSimulatePayment 200/400/401/409/503|EXT W|
|POST /v1/provider/referral|[money L104](../../api/internal/httpapi/money.go#L104)|API postProviderReferral 200/400/401/409/503|OWN W|
|POST /v1/provider/sms/contact|[money L344](../../api/internal/httpapi/money.go#L344)|API providerSMSContactSave 200|EXT W|
|POST /v1/provider/subscription/purchase|[money L96](../../api/internal/httpapi/money.go#L96)|API postProviderSubscriptionPurchase 200/400/401/409/503|EXT W|
|POST /v1/provider/wallet/outgoing/{id}/cancel|[money L115](../../api/internal/httpapi/money.go#L115)|API providerCancelOutgoing 200/400/401/409/503|EXT W|
|POST /v1/provider/wallet/refunds|[money L164](../../api/internal/httpapi/money.go#L164)|API providerWalletRefund 200/400/401/409/503|EXT W|
|POST /v1/provider/wallet/sms|[money L198](../../api/internal/httpapi/money.go#L198)|API providerWalletSMS 200/400/401/409/503|EXT W|
|POST /v1/provider/wallet/withdrawals|[money L221](../../api/internal/httpapi/money.go#L221)|API postV1ProviderWalletWithdrawals 200/400/401/409/503|EXT W|
|POST /v1/provider/workspace|[shop L105](../../api/internal/httpapi/shop.go#L105)|API saveWorkspace 200/default|OWN W|
|POST /v1/public/business/{id}/view|[shop L234](../../api/internal/httpapi/shop.go#L234)|API recordProfileView 204/default|PUB W|
|POST /v1/public/businesses/{username}/quote|[booking L59](../../api/internal/httpapi/booking.go#L59)|API quoteCustomerBooking 200/default|BK W|
|POST /v1/public/sms/unsubscribe|[money L382](../../api/internal/httpapi/money.go#L382)|API postV1PublicSmsUnsubscribe 200/400/401/409/503|EXT W|
|PUT /v1/customer/bookings/{id}/rating|[reviews L150](../../api/internal/httpapi/reviews.go#L150)|API saveOwnBookingRating 200/default|BK W|
|PUT /v1/customer/businesses/{username}/review|[reviews L119](../../api/internal/httpapi/reviews.go#L119)|API saveOwnBusinessReview 200/default|OWN W|
|PUT /v1/customer/favorites/{businessID}|[favorites L64](../../api/internal/httpapi/favorites.go#L64)|API setCustomerFavorite 200/default|OWN W|
|PUT /v1/customer/offers/preferences|[offers L233](../../api/internal/httpapi/offers.go#L233)|API saveOfferPreferences 200/default|OWN W|
|PUT /v1/provider/offers/{id}|[offers L113](../../api/internal/httpapi/offers.go#L113)|API updateOffer 200/default|OWN W|
|PUT /v1/provider/plan-interest/{plan}|[plan_interest L37](../../api/internal/httpapi/plan_interest.go#L37)|API setPlanInterest 200/default|OWN W|
|PUT /v1/provider/workspace/subdomain|[subdomain L45](../../api/internal/httpapi/subdomain.go#L45)|API claimProviderSubdomain 200/default|OWN W|
