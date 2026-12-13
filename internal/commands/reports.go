package commands

import (
	"github.com/spf13/cobra"
)

var (
	reportsFromDate      string
	reportsToDate        string
	reportsIncludeDetail bool
)

var reportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "Bounded report reads (tax summary)",
}

var reportsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available reports",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "reports", "list_available", nil)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var reportsTaxSummaryCmd = &cobra.Command{
	Use:   "tax-summary",
	Short: "Period tax totals by rate",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if reportsFromDate != "" {
			params["from_date"] = reportsFromDate
		}
		if reportsToDate != "" {
			params["to_date"] = reportsToDate
		}
		if cmd.Flags().Changed("include-detail") && reportsIncludeDetail {
			params["include_detail"] = true
		}
		res, err := d.Call(ctx(), "reports", "tax_summary", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

func init() {
	reportsTaxSummaryCmd.Flags().StringVar(&reportsFromDate, "from-date", "", "Start date YYYY-MM-DD (default: start of month)")
	reportsTaxSummaryCmd.Flags().StringVar(&reportsToDate, "to-date", "", "End date YYYY-MM-DD (default: today)")
	reportsTaxSummaryCmd.Flags().BoolVar(&reportsIncludeDetail, "include-detail", false, "Include per-line detail_lines")

	reportsCmd.AddCommand(reportsListCmd, reportsTaxSummaryCmd)
}
