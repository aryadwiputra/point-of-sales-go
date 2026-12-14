package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_02_000000_create_tenants_table", Run: createTenantsTable},
	{Name: "0001_01_03_000000_create_tenant_memberships_table", Run: createTenantMembershipsTable},
	{Name: "0001_01_02_000001_create_plans_table", Run: createPlansTable},
	{Name: "0001_01_02_000002_create_subscriptions_table", Run: createSubscriptionsTable},
	{Name: "0001_01_02_000003_create_outlets_table", Run: createOutletsTable},
	{Name: "0001_01_02_000004_create_warehouses_table", Run: createWarehousesTable},
	{Name: "0001_01_02_000005_create_user_outlets_table", Run: createUserOutletsTable},
	{Name: "0001_01_02_000006_add_tenant_id_to_users_table", Run: addTenantIDToUsersTable},
	{Name: "0001_02_00_000000_create_pos_core_tables", Run: createPosCoreTables},
	{Name: "0001_03_00_000000_create_inventory_tables", Run: createInventoryTables},
	{Name: "0001_04_00_000000_create_finance_tables", Run: createFinanceTables},
	{Name: "0001_05_00_000000_create_fb_tables", Run: createFbTables},
	{Name: "0001_06_00_000000_create_crm_api_tables", Run: createCrmApiTables},
	{Name: "0001_07_00_000000_create_settings_and_categories_tables", Run: createSettingsAndCategoriesTables},
	{Name: "0001_08_00_000000_create_payment_tables", Run: createPaymentTables},
	{Name: "0001_09_00_000000_create_modifier_snapshot_tables", Run: createModifierSnapshotTables},
	{Name: "0001_10_00_000000_create_return_credit_tables", Run: createReturnCreditTables},
	{Name: "0001_11_00_000000_add_credit_to_transactions", Run: addCreditToTransactions},
	{Name: "0001_12_00_000000_repoint_transaction_customer_fk", Run: repointTransactionCustomerFK},
	{Name: "0001_13_00_000000_create_complex_pricing_tables", Run: createComplexPricingTables},
	{Name: "0001_14_00_000000_create_audit_logs_table", Run: createAuditLogTable},
	{Name: "0001_15_00_000000_create_sales_return_tables", Run: createSalesReturnTables},
	{Name: "0001_16_00_000000_create_tax_columns", Run: createTaxColumns},
	{Name: "0001_17_00_000000_add_discount_approval_to_transactions", Run: addDiscountApprovalToTransactions},
	{Name: "0001_18_00_000000_create_dine_session_bill_tables", Run: createDineSessionBillTables},
}
