package commands

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/turgs/rstar-cli/internal/output"
)

var (
	clientsPage    int
	clientsPerPage int
	clientsSearch  string
	clientsFields  string
)

var clientsCmd = &cobra.Command{
	Use:   "clients",
	Short: "Client records, callouts, and session counters (P1 PHI - handle carefully)",
}

var clientsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List clients",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if clientsPage > 0 {
			params["page"] = strconv.Itoa(clientsPage)
		}
		if clientsPerPage > 0 {
			params["per_page"] = strconv.Itoa(clientsPerPage)
		}
		if clientsSearch != "" {
			params["search"] = clientsSearch
		}
		if clientsFields != "" {
			params["fields"] = clientsFields
		}
		res, err := d.Call(ctx(), "clients", "list", params)
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label: "show", Command: "rstar clients show ID --json", Hint: "Replace ID with a client id",
		})
	},
}

var clientsShowCmd = &cobra.Command{
	Use:   "show ID",
	Short: "Show one client",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{"id": args[0]}
		if clientsFields != "" {
			params["fields"] = clientsFields
		}
		res, err := d.Call(ctx(), "clients", "show", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var clientsSignificantDatesListCmd = &cobra.Command{
	Use:   "significant-dates CLIENT_ID",
	Short: "List significant dates for a client",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "list_significant_dates", map[string]any{
			"client_id": args[0],
		})
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label:   "show",
			Command: "rstar clients significant-date CLIENT_ID DATE_ID --json",
			Hint:    "Replace CLIENT_ID and DATE_ID",
		})
	},
}

var clientsSignificantDateShowCmd = &cobra.Command{
	Use:   "significant-date CLIENT_ID DATE_ID",
	Short: "Show one significant date for a client",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "show_significant_date", map[string]any{
			"client_id": args[0],
			"id":        args[1],
		})
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var clientsSessionCountersListCmd = &cobra.Command{
	Use:   "session-counters CLIENT_ID",
	Short: "List session counters for a client",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "list_session_counters", map[string]any{
			"client_id": args[0],
		})
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label:   "show",
			Command: "rstar clients session-counter CLIENT_ID COUNTER_ID --json",
			Hint:    "Replace CLIENT_ID and COUNTER_ID with ids from the list",
		})
	},
}

var clientsSessionCounterShowCmd = &cobra.Command{
	Use:   "session-counter CLIENT_ID COUNTER_ID",
	Short: "Show one session counter (includes recent_draws)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "show_session_counter", map[string]any{
			"client_id": args[0],
			"id":        args[1],
		})
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

var clientsCalloutsListCmd = &cobra.Command{
	Use:   "callouts CLIENT_ID",
	Short: "List callouts (staff notes) for a client",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "list_callouts", map[string]any{
			"client_id": args[0],
		})
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label:   "show",
			Command: "rstar clients callout CLIENT_ID CALLOUT_ID --json",
			Hint:    "Replace CLIENT_ID and CALLOUT_ID with ids from the list",
		})
	},
}

var clientsCalloutShowCmd = &cobra.Command{
	Use:   "callout CLIENT_ID CALLOUT_ID",
	Short: "Show one callout (staff note) for a client",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		res, err := d.Call(ctx(), "clients", "show_callout", map[string]any{
			"client_id": args[0],
			"id":        args[1],
		})
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

func init() {
	clientsListCmd.Flags().IntVar(&clientsPage, "page", 0, "Page number")
	clientsListCmd.Flags().IntVar(&clientsPerPage, "per-page", 0, "Page size (max 100)")
	clientsListCmd.Flags().StringVar(&clientsSearch, "search", "", "Search name/email")
	clientsListCmd.Flags().StringVar(&clientsFields, "fields", "", "Sparse fields")
	clientsShowCmd.Flags().StringVar(&clientsFields, "fields", "", "Sparse fields")
	clientsCmd.AddCommand(
		clientsListCmd,
		clientsShowCmd,
		clientsSignificantDatesListCmd,
		clientsSignificantDateShowCmd,
		clientsSessionCountersListCmd,
		clientsSessionCounterShowCmd,
		clientsCalloutsListCmd,
		clientsCalloutShowCmd,
	)
}
