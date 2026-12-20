package commands

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/turgs/rstar-cli/internal/output"
)

var (
	billingPage       int
	billingPerPage    int
	billingSearch     string
	billingStatus     string
	billingClientID   string
	billingFields     string
	billingView       string
	paymentsPage      int
	paymentsPerPage   int
	paymentsInvoiceID string
	paymentsFrom      string
	paymentsTo        string
	paymentsFields    string
	creditsPage       int
	creditsPerPage    int
	creditsClientID   string
	creditsStatus     string
	creditsFields     string
	unbilledPage      int
	unbilledPerPage   int
	taxTypesPage      int
	taxTypesPerPage   int
)

var billingCmd = &cobra.Command{
	Use:   "billing",
	Short: "Invoices, payments, credits, tax types/mode, and unbilled appointments",
}

var billingInvoicesListCmd = &cobra.Command{
	Use:   "invoices",
	Short: "List invoices",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if billingPage > 0 {
			params["page"] = strconv.Itoa(billingPage)
		}
		if billingPerPage > 0 {
			params["per_page"] = strconv.Itoa(billingPerPage)
		}
		if billingSearch != "" {
			params["search"] = billingSearch
		}
		if billingStatus != "" {
			params["status"] = billingStatus
		}
		if billingClientID != "" {
			params["client_id"] = billingClientID
		}
		if billingFields != "" {
			params["fields"] = billingFields
		}
		res, err := d.Call(ctx(), "billing", "list_invoices", params)
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label: "show", Command: "rstar billing invoice ID --json", Hint: "Replace ID with an invoice id",
		})
	},
}

var billingInvoiceShowCmd = &cobra.Command{
	Use:   "invoice ID",
	Short: "Show one invoice",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{"id": args[0]}
		if billingFields != "" {
			params["fields"] = billingFields
		}
		if billingView != "" {
			params["view"] = billingView
		}
		res, err := d.Call(ctx(), "billing", "show_invoice", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var billingPaymentsListCmd = &cobra.Command{
	Use:   "payments",
	Short: "List payments",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if paymentsPage > 0 {
			params["page"] = strconv.Itoa(paymentsPage)
		}
		if paymentsPerPage > 0 {
			params["per_page"] = strconv.Itoa(paymentsPerPage)
		}
		if paymentsInvoiceID != "" {
			params["invoice_id"] = paymentsInvoiceID
		}
		if paymentsFrom != "" {
			params["from"] = paymentsFrom
		}
		if paymentsTo != "" {
			params["to"] = paymentsTo
		}
		if paymentsFields != "" {
			params["fields"] = paymentsFields
		}
		res, err := d.Call(ctx(), "billing", "list_payments", params)
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label: "show", Command: "rstar billing payment ID --json", Hint: "Replace ID with a payment id",
		})
	},
}

var billingPaymentShowCmd = &cobra.Command{
	Use:   "payment ID",
	Short: "Show one payment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "billing", "show_payment", map[string]any{"id": args[0]})
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var billingCreditsListCmd = &cobra.Command{
	Use:   "credits",
	Short: "List credits",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if creditsPage > 0 {
			params["page"] = strconv.Itoa(creditsPage)
		}
		if creditsPerPage > 0 {
			params["per_page"] = strconv.Itoa(creditsPerPage)
		}
		if creditsClientID != "" {
			params["client_id"] = creditsClientID
		}
		if creditsStatus != "" {
			params["status"] = creditsStatus
		}
		if creditsFields != "" {
			params["fields"] = creditsFields
		}
		res, err := d.Call(ctx(), "billing", "list_credits", params)
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label: "show", Command: "rstar billing credit ID --json", Hint: "Replace ID with a credit id",
		})
	},
}

var billingCreditShowCmd = &cobra.Command{
	Use:   "credit ID",
	Short: "Show one credit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "billing", "show_credit", map[string]any{"id": args[0]})
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var billingUnbilledCmd = &cobra.Command{
	Use:   "unbilled",
	Short: "List clients with eligible unbilled past appointments",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if unbilledPage > 0 {
			params["page"] = strconv.Itoa(unbilledPage)
		}
		if unbilledPerPage > 0 {
			params["per_page"] = strconv.Itoa(unbilledPerPage)
		}
		res, err := d.Call(ctx(), "billing", "list_unbilled_appointments", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var billingTaxTypesListCmd = &cobra.Command{
	Use:   "tax-types",
	Short: "List non-archived tax types (invoice line rates)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if taxTypesPage > 0 {
			params["page"] = strconv.Itoa(taxTypesPage)
		}
		if taxTypesPerPage > 0 {
			params["per_page"] = strconv.Itoa(taxTypesPerPage)
		}
		res, err := d.Call(ctx(), "billing", "list_tax_types", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var billingTaxCalculationShowCmd = &cobra.Command{
	Use:   "tax-calculation",
	Short: "Show practice tax calculation mode (inclusive|exclusive|none)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "billing", "show_tax_calculation", nil)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

func init() {
	billingInvoicesListCmd.Flags().IntVar(&billingPage, "page", 0, "Page number")
	billingInvoicesListCmd.Flags().IntVar(&billingPerPage, "per-page", 0, "Page size (max 100)")
	billingInvoicesListCmd.Flags().StringVar(&billingSearch, "search", "", "Search term")
	billingInvoicesListCmd.Flags().StringVar(&billingStatus, "status", "", "Invoice status id")
	billingInvoicesListCmd.Flags().StringVar(&billingClientID, "client-id", "", "Client id")
	billingInvoicesListCmd.Flags().StringVar(&billingFields, "fields", "", "Sparse fields")

	billingInvoiceShowCmd.Flags().StringVar(&billingFields, "fields", "", "Sparse fields")
	billingInvoiceShowCmd.Flags().StringVar(&billingView, "view", "", "summary omits line items/payments")

	billingPaymentsListCmd.Flags().IntVar(&paymentsPage, "page", 0, "Page number")
	billingPaymentsListCmd.Flags().IntVar(&paymentsPerPage, "per-page", 0, "Page size (max 100)")
	billingPaymentsListCmd.Flags().StringVar(&paymentsInvoiceID, "invoice-id", "", "Invoice id")
	billingPaymentsListCmd.Flags().StringVar(&paymentsFrom, "from", "", "Payment date >= YYYY-MM-DD")
	billingPaymentsListCmd.Flags().StringVar(&paymentsTo, "to", "", "Payment date <= YYYY-MM-DD")
	billingPaymentsListCmd.Flags().StringVar(&paymentsFields, "fields", "", "Sparse fields")

	billingCreditsListCmd.Flags().IntVar(&creditsPage, "page", 0, "Page number")
	billingCreditsListCmd.Flags().IntVar(&creditsPerPage, "per-page", 0, "Page size (max 100)")
	billingCreditsListCmd.Flags().StringVar(&creditsClientID, "client-id", "", "Client id")
	billingCreditsListCmd.Flags().StringVar(&creditsStatus, "status", "", "Credit status id (1=draft, 2=active, 3=void)")
	billingCreditsListCmd.Flags().StringVar(&creditsFields, "fields", "", "Sparse fields")

	billingUnbilledCmd.Flags().IntVar(&unbilledPage, "page", 0, "Page number")
	billingUnbilledCmd.Flags().IntVar(&unbilledPerPage, "per-page", 0, "Page size (max 100)")

	billingTaxTypesListCmd.Flags().IntVar(&taxTypesPage, "page", 0, "Page number")
	billingTaxTypesListCmd.Flags().IntVar(&taxTypesPerPage, "per-page", 0, "Page size (max 100)")

	billingCmd.AddCommand(
		billingInvoicesListCmd,
		billingInvoiceShowCmd,
		billingPaymentsListCmd,
		billingPaymentShowCmd,
		billingCreditsListCmd,
		billingCreditShowCmd,
		billingTaxTypesListCmd,
		billingTaxCalculationShowCmd,
		billingUnbilledCmd,
	)
}
