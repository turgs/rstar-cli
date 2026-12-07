package commands

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/turgs/rstar-cli/internal/output"
)

var (
	settingsLocPage        int
	settingsLocPerPage     int
	settingsLocSearch      string
	settingsPracPage       int
	settingsPracPerPage    int
	settingsPracLocationID string
)

var settingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "Locations and practitioners",
}

var settingsLocationsCmd = &cobra.Command{
	Use:   "locations",
	Short: "List locations",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if settingsLocPage > 0 {
			params["page"] = strconv.Itoa(settingsLocPage)
		}
		if settingsLocPerPage > 0 {
			params["per_page"] = strconv.Itoa(settingsLocPerPage)
		}
		if settingsLocSearch != "" {
			params["search"] = settingsLocSearch
		}
		res, err := d.Call(ctx(), "settings", "list_locations", params)
		if err != nil {
			return err
		}
		return printResult(res, output.Breadcrumb{
			Label: "practitioners", Command: "rstar settings practitioners --json", Hint: "List practitioners (optional --location-id)",
		})
	},
}

var settingsPractitionersCmd = &cobra.Command{
	Use:   "practitioners",
	Short: "List practitioners",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		d, _, err := dispatcher(false)
		if err != nil {
			return err
		}
		params := map[string]any{}
		if settingsPracPage > 0 {
			params["page"] = strconv.Itoa(settingsPracPage)
		}
		if settingsPracPerPage > 0 {
			params["per_page"] = strconv.Itoa(settingsPracPerPage)
		}
		if settingsPracLocationID != "" {
			params["location_id"] = settingsPracLocationID
		}
		res, err := d.Call(ctx(), "settings", "list_practitioners", params)
		if err != nil {
			return err
		}
		return printResult(res)
	},
}

func init() {
	settingsLocationsCmd.Flags().IntVar(&settingsLocPage, "page", 0, "Page number")
	settingsLocationsCmd.Flags().IntVar(&settingsLocPerPage, "per-page", 0, "Page size (max 100)")
	settingsLocationsCmd.Flags().StringVar(&settingsLocSearch, "search", "", "Name/address search")

	settingsPractitionersCmd.Flags().IntVar(&settingsPracPage, "page", 0, "Page number")
	settingsPractitionersCmd.Flags().IntVar(&settingsPracPerPage, "per-page", 0, "Page size (max 100)")
	settingsPractitionersCmd.Flags().StringVar(&settingsPracLocationID, "location-id", "", "Limit to practitioners at this location")

	settingsCmd.AddCommand(settingsLocationsCmd, settingsPractitionersCmd)
}
