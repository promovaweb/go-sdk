package asaasmcp

import sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"

// optionalTools returns all optional Asaas MCP tools across feature groups
// (excluding the isolated "money_out" group, which requires WithMoneyOut).
func optionalTools(accounts *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	tools := paymentAndCustomerTools(accounts)
	tools = append(tools, subscriptionAndLinkTools(accounts)...)
	tools = append(tools, pixAndFinanceTools(accounts)...)
	tools = append(tools, fiscalWebhooksAndMiscTools(accounts, cfg)...)
	return tools
}
