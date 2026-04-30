package lunchmoney

import (
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Cidan/lunchmoney-go/internal/lmtypes"
)

// Date is the date alias used by the Lunch Money API for fields like
// `start_date`, `end_date`, and transaction `date`.
//
// Marshalling / unmarshalling round-trips through ISO 8601 YYYY-MM-DD.
type Date = openapi_types.Date

// Domain types — re-exports of the generated DTOs.
type (
	User                 = lmtypes.UserObject
	Currency             = lmtypes.CurrencyEnum
	AccountType          = lmtypes.AccountTypeEnum
	Category             = lmtypes.CategoryObject
	ChildCategory        = lmtypes.ChildCategoryObject
	ManualAccount        = lmtypes.ManualAccountObject
	PlaidAccount         = lmtypes.PlaidAccountObject
	Transaction          = lmtypes.TransactionObject
	ChildTransaction     = lmtypes.ChildTransactionObject
	Tag                  = lmtypes.TagObject
	Recurring            = lmtypes.RecurringObject
	BudgetSettings       = lmtypes.BudgetSettingsResponseObject
	Budget               = lmtypes.BudgetUpsertResponseObject
	Summary              = lmtypes.SummaryResponseObject
	SummaryCategory      = lmtypes.SummaryCategoryObject
	SummaryTotals        = lmtypes.SummaryTotalsObject
	TransactionAttachment = lmtypes.TransactionAttachmentObject
	SkippedDuplicate     = lmtypes.SkippedExistingExternalIdObject
)

// Status / source enum re-exports.
type (
	TransactionStatus = lmtypes.TransactionObjectStatus
	TransactionSource = lmtypes.TransactionObjectSource
	ManualAccountStatus = lmtypes.ManualAccountObjectStatus
	PlaidAccountStatus  = lmtypes.PlaidAccountObjectStatus
	RecurringSource     = lmtypes.RecurringObjectSource
	RecurringStatus     = lmtypes.RecurringObjectStatus
)

// Request body re-exports — used by the create/update methods on each
// resource service.
type (
	CreateCategoryParams      = lmtypes.CreateCategoryRequestObject
	UpdateCategoryParams      = lmtypes.UpdateCategoryRequestObject
	CreateManualAccountParams = lmtypes.CreateManualAccountRequestObject
	UpdateManualAccountParams = lmtypes.UpdateManualAccountRequestObject
	CreateTagParams           = lmtypes.CreateTagRequestObject
	UpdateTagParams           = lmtypes.UpdateTagRequestObject
	InsertTransaction         = lmtypes.InsertTransactionObject
	UpdateTransactionBody     = lmtypes.UpdateTransactionObject
	UpsertBudgetParams        = lmtypes.UpsertBudgetRequestObject
	GroupTransactionsBody     = lmtypes.GroupTransactionsJSONBody
	SplitTransactionBody      = lmtypes.SplitTransactionJSONBody
	BulkUpdateTransactionsBody = lmtypes.UpdateTransactionsJSONBody
)

// Pre-defined enum values.
const (
	CategoriesFormatNested    = lmtypes.GetAllCategoriesParamsFormat("nested")
	CategoriesFormatFlattened = lmtypes.GetAllCategoriesParamsFormat("flattened")
)
