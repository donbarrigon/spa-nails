package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000000_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_05_000001_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_05_000002_create_tokens_table", Run: createTokensTable},
	{Name: "2026_12_05_000003_create_extras_table", Run: createExtrasTable},
	{Name: "2026_12_05_000004_create_services_table", Run: createServicesTable},
	{Name: "2026_12_05_000005_create_history_table", Run: createHistoryTable},
	{Name: "2026_12_05_000006_create_trash_table", Run: createTrashTable},
	{Name: "2026_12_06_000000_create_closures_table", Run: createClosuresTable},
	{Name: "2026_12_06_000001_create_time_offs_table", Run: createTimeOffsTable},
	{Name: "2026_12_06_000002_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_06_000003_create_appointments_table", Run: createAppointmentsTable},
	{Name: "2026_12_07_000000_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_07_000001_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_07_000002_grant_conversation_permissions", Run: grantConversationPermissions},
	{Name: "2026_12_07_000003_create_appointment_requests_table", Run: createAppointmentRequestsTable},
	{Name: "2026_12_08_000000_create_accounts_table", Run: createAccountsTable},
	{Name: "2026_12_08_000001_create_promotions_table", Run: createPromotionsTable},
	{Name: "2026_12_08_000002_grant_account_permissions", Run: grantAccountPermissions},
	{Name: "2026_12_20_000000_add_notice_columns", Run: addNoticeColumns},
	{Name: "2026_12_20_000001_create_products_table", Run: createProductsTable},
	{Name: "2026_12_20_000002_grant_product_permissions", Run: grantProductPermissions},
	{Name: "2026_12_21_000000_create_purchases_table", Run: createPurchasesTable},
	{Name: "2026_12_21_000001_grant_purchase_permissions", Run: grantPurchasePermissions},
	{Name: "2026_12_22_000000_create_internal_orders_table", Run: createInternalOrdersTable},
	{Name: "2026_12_22_000001_grant_supply_permissions", Run: grantSupplyPermissions},
}
