package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/paths"
	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/secrets"
	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/snaptrade"
	"github.com/rnnh-code/unofficial-wealthsimple-agent-cli/internal/store"
)

type Config struct {
	StorePath string
	Out       io.Writer
	Secrets   secrets.Store
}

func NewRoot(cfg Config) *cobra.Command {
	if cfg.StorePath == "" {
		cfg.StorePath = paths.StorePath()
	}
	if cfg.Out == nil {
		cfg.Out = os.Stdout
	}
	if cfg.Secrets == nil {
		k := secrets.NewKeychain()
		cfg.Secrets = k
	}

	root := &cobra.Command{
		Use:   "wealthsimple",
		Short: "Unofficial read-only Wealthsimple agent CLI",
		Long:  "An unofficial, local, read-only command center for Wealthsimple investment data synced through SnapTrade and exposed to agents through CLI and MCP surfaces.",
	}
	root.AddCommand(
		connectCmd(cfg),
		syncCmd(cfg),
		accountsCmd(cfg),
		holdingsCmd(cfg),
		activityCmd(cfg),
		snapshotCmd(cfg),
		searchCmd(cfg),
		doctorCmd(cfg),
		diagnoseCmd(cfg),
		wipeCmd(cfg),
	)
	return root
}

func diagnoseCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "diagnose-live",
		Short: "Check what SnapTrade currently sees without printing secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			stCfg, err := resolveSnapTradeConfig(cfg.Secrets, "", "", "", "")
			if err != nil {
				return err
			}
			report, err := snaptrade.NewClient(stCfg).Diagnostics(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, report)
			}
			fmt.Fprintf(cfg.Out, "Connections seen by SnapTrade: %d\n", report.ConnectionCount)
			for _, c := range report.Connections {
				fmt.Fprintf(cfg.Out, "- %s %s %s\n", c.Name, c.ID, c.Status)
			}
			fmt.Fprintf(cfg.Out, "Accounts seen by SnapTrade: %d\n", report.RawAccountCount)
			for _, a := range report.Accounts {
				willSync := "no"
				if a.WillSync {
					willSync = "yes"
				}
				fmt.Fprintf(cfg.Out, "- %s %s category=%s raw_type=%s will_sync=%s\n", a.InstitutionName, a.Name, a.Category, a.RawType, willSync)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func Execute() error {
	return NewRoot(Config{}).Execute()
}

func connectCmd(cfg Config) *cobra.Command {
	var userID, userSecret, clientID, consumerKey, customRedirect, broker string
	var noOpen bool
	cmd := &cobra.Command{
		Use:   "connect",
		Short: "Open the read-only SnapTrade Wealthsimple connection portal",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			resolved, err := resolveSnapTradeConfig(cfg.Secrets, userID, userSecret, clientID, consumerKey)
			if err != nil {
				return err
			}
			if resolved.UserSecret == "" {
				c := snaptrade.NewClient(resolved)
				secret, err := c.RegisterUser(ctx, resolved.UserID)
				if err != nil {
					if snaptrade.IsPersonalKeyUserLimit(err) {
						return fmt.Errorf("this SnapTrade personal key already has its one allowed user; pass the existing SnapTrade user secret with --user-secret, set SNAPTRADE_USER_SECRET, or rotate/delete/recreate the personal user in SnapTrade")
					}
					return fmt.Errorf("register SnapTrade user: %w", err)
				}
				resolved.UserSecret = secret
				if err := cfg.Secrets.Set("snaptrade_user_secret", secret); err != nil {
					return err
				}
			}
			if err := saveResolvedSecrets(cfg.Secrets, resolved); err != nil {
				return err
			}
			session, err := snaptrade.NewClient(resolved).LoginPortal(ctx, snaptrade.LoginOptions{
				Broker:         broker,
				CustomRedirect: customRedirect,
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cfg.Out, "Open this read-only SnapTrade connection URL, then choose Wealthsimple in the portal:\n%s\n", session.RedirectURI)
			if !noOpen {
				_ = exec.Command("open", session.RedirectURI).Start()
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&userID, "user-id", "", "Local SnapTrade user ID (stored in Keychain)")
	cmd.Flags().StringVar(&userSecret, "user-secret", "", "Existing SnapTrade user secret (stored in Keychain; not your Wealthsimple password)")
	cmd.Flags().StringVar(&clientID, "client-id", "", "SnapTrade client ID (stored in Keychain)")
	cmd.Flags().StringVar(&consumerKey, "consumer-key", "", "SnapTrade consumer key (stored in Keychain)")
	cmd.Flags().StringVar(&broker, "broker", "", "Optional SnapTrade broker slug; leave blank to choose in the portal")
	cmd.Flags().StringVar(&customRedirect, "redirect", "", "Optional SnapTrade redirect URL")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "Print the portal URL without opening a browser")
	return cmd
}

func syncCmd(cfg Config) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Refresh local read-only Wealthsimple investment data",
		RunE: func(cmd *cobra.Command, args []string) error {
			stCfg, err := resolveSnapTradeConfig(cfg.Secrets, "", "", "", "")
			if err != nil {
				return err
			}
			data, err := snaptrade.NewClient(stCfg).SyncInvestmentData(cmd.Context())
			if err != nil {
				return err
			}
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			if err := s.SaveSync(cmd.Context(), data); err != nil {
				return err
			}
			fmt.Fprintf(cfg.Out, "Synced %d investing account(s), %d holding(s), and %d activity row(s).\n", len(data.Accounts), len(data.Holdings), len(data.Activities))
			if len(data.Accounts) == 0 {
				fmt.Fprintln(cfg.Out, "No investing accounts were returned by SnapTrade yet. Complete the browser connection portal, wait a minute for SnapTrade to sync, then run `wealthsimple sync` again.")
			}
			return nil
		},
	}
}

func accountsCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "accounts",
		Short: "List synced Wealthsimple investment accounts",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			rows, err := s.ListAccounts(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, rows)
			}
			tw := tabwriter.NewWriter(cfg.Out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tTYPE\tBALANCE")
			for _, a := range rows {
				fmt.Fprintf(tw, "%s\t%s\t%.2f %s\n", a.Name, a.Category, a.BalanceAmount, a.BalanceCurrency)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func holdingsCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:     "holdings",
		Aliases: []string{"positions"},
		Short:   "List synced holdings",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			rows, err := s.ListHoldings(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, rows)
			}
			tw := tabwriter.NewWriter(cfg.Out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "SYMBOL\tUNITS\tPRICE\tVALUE")
			for _, h := range rows {
				fmt.Fprintf(tw, "%s\t%.4g\t%.2f\t%.2f %s\n", h.Symbol, h.Units, h.Price, h.MarketValue, h.Currency)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func activityCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "activity",
		Short: "List synced account activity",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			rows, err := s.ListActivities(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, rows)
			}
			tw := tabwriter.NewWriter(cfg.Out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "DATE\tTYPE\tSYMBOL\tAMOUNT\tDESCRIPTION")
			for _, a := range rows {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%.2f %s\t%s\n", a.TradeDate, a.Type, a.Symbol, a.Amount, a.Currency, a.Description)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func snapshotCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "Show a descriptive portfolio snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			snap, err := s.Snapshot(cmd.Context())
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, snap)
			}
			fmt.Fprintf(cfg.Out, "Accounts: %d\nHoldings: %d\nActivities: %d\n", snap.AccountCount, snap.HoldingCount, snap.ActivityCount)
			for currency, total := range snap.TotalByCurrency {
				fmt.Fprintf(cfg.Out, "Total %s: %.2f\n", currency, total)
			}
			if len(snap.TopHoldings) > 0 {
				fmt.Fprintln(cfg.Out, "\nTop holdings")
				for _, h := range snap.TopHoldings {
					fmt.Fprintf(cfg.Out, "- %s: %.2f %s\n", h.Symbol, h.MarketValue, h.Currency)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func searchCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	var limit int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search synced accounts, holdings, and activity",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			rows, err := s.Search(cmd.Context(), args[0], limit)
			if err != nil {
				return err
			}
			if jsonOut {
				return writeJSON(cfg.Out, rows)
			}
			for _, r := range rows {
				fmt.Fprintf(cfg.Out, "%s\t%s\t%s\n", r.Kind, r.Title, r.Subtitle)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	cmd.Flags().IntVar(&limit, "limit", 25, "Maximum results")
	return cmd
}

func doctorCmd(cfg Config) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check local setup without printing secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			report := map[string]any{
				"database_path": cfg.StorePath,
				"database_exists": func() bool {
					_, err := os.Stat(cfg.StorePath)
					return err == nil
				}(),
			}
			for _, key := range []string{"snaptrade_client_id", "snaptrade_consumer_key", "snaptrade_user_id", "snaptrade_user_secret"} {
				_, ok, _ := cfg.Secrets.Get(key)
				report[key+"_set"] = ok || os.Getenv(envName(key)) != ""
			}
			if jsonOut {
				return writeJSON(cfg.Out, report)
			}
			fmt.Fprintf(cfg.Out, "Database: %s\n", cfg.StorePath)
			for k, v := range report {
				if strings.HasSuffix(k, "_set") {
					fmt.Fprintf(cfg.Out, "%s: %v\n", k, v)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output JSON")
	return cmd
}

func wipeCmd(cfg Config) *cobra.Command {
	return &cobra.Command{
		Use:   "wipe",
		Short: "Delete synced local finance data but keep Keychain credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Open(cfg.StorePath)
			if err != nil {
				return err
			}
			defer s.Close()
			if err := s.Wipe(); err != nil {
				return err
			}
			fmt.Fprintln(cfg.Out, "Synced local finance data wiped. Keychain credentials were not deleted.")
			return nil
		},
	}
}

func resolveSnapTradeConfig(secretStore secrets.Store, userID, userSecret, clientID, consumerKey string) (snaptrade.Config, error) {
	cfg := snaptrade.Config{
		BaseURL:     getenvDefault("SNAPTRADE_BASE_URL", "https://api.snaptrade.com/api/v1"),
		ClientID:    firstNonEmpty(clientID, os.Getenv("SNAPTRADE_CLIENT_ID")),
		ConsumerKey: firstNonEmpty(consumerKey, os.Getenv("SNAPTRADE_CONSUMER_KEY")),
		UserID:      firstNonEmpty(userID, os.Getenv("SNAPTRADE_USER_ID")),
		UserSecret:  firstNonEmpty(userSecret, os.Getenv("SNAPTRADE_USER_SECRET")),
	}
	if cfg.ClientID == "" {
		cfg.ClientID, _, _ = secretStore.Get("snaptrade_client_id")
	}
	if cfg.ConsumerKey == "" {
		cfg.ConsumerKey, _, _ = secretStore.Get("snaptrade_consumer_key")
	}
	if cfg.UserID == "" {
		cfg.UserID, _, _ = secretStore.Get("snaptrade_user_id")
	}
	if cfg.UserID == "" {
		cfg.UserID = "rai"
	}
	if cfg.UserSecret == "" {
		cfg.UserSecret, _, _ = secretStore.Get("snaptrade_user_secret")
	}
	if cfg.ClientID == "" || cfg.ConsumerKey == "" {
		return cfg, fmt.Errorf("missing SnapTrade client credentials; pass --client-id and --consumer-key once, or set SNAPTRADE_CLIENT_ID and SNAPTRADE_CONSUMER_KEY")
	}
	return cfg, nil
}

func saveResolvedSecrets(secretStore secrets.Store, cfg snaptrade.Config) error {
	for key, value := range map[string]string{
		"snaptrade_client_id":    cfg.ClientID,
		"snaptrade_consumer_key": cfg.ConsumerKey,
		"snaptrade_user_id":      cfg.UserID,
		"snaptrade_user_secret":  cfg.UserSecret,
	} {
		if value == "" {
			continue
		}
		if err := secretStore.Set(key, value); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func getenvDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envName(key string) string {
	return strings.ToUpper(key)
}
