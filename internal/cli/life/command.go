package life

import (
	"fmt"

	"github.com/mucize/mios/internal/lifeos/leakage"
	"github.com/mucize/mios/internal/lifeos/runtime"
	"github.com/mucize/mios/internal/lifeos/snapshot"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {

	cmd := &cobra.Command{
		Use:   "life",
		Short: "MIOS Personal Finance LifeOS",
	}

	cmd.AddCommand(
		analyzeCommand(),
	)

	return cmd
}

func analyzeCommand() *cobra.Command {

	return &cobra.Command{
		Use:   "analyze",
		Short: "Analyze personal financial health",

		Run: func(cmd *cobra.Command, args []string) {

			engine := runtime.NewEngine()

			userSnapshot := snapshot.FinancialSnapshot{

				ID: "LOCAL-USER",

				NetWorth: 50000,

				CashFlow: snapshot.CashFlow{
					Income:  5000,
					Expense: 2500,
				},

				WalletCount:       3,
				TransactionCount:  120,
				FeesPaid:          35,
				RiskScore:         20,
				SubscriptionCount: 2,
			}

			transactions := []leakage.Transaction{

				{
					Type:     "PAYMENT",
					Amount:   25,
					Fee:      1,
					Category: "subscription",
				},

				{
					Type:     "TRANSFER",
					Amount:   100,
					Fee:      10,
					Category: "network",
				},
			}

			report := engine.Analyze(
				userSnapshot,
				transactions,
			)

			fmt.Println("========================")
			fmt.Println("       MIOS LIFEOS")
			fmt.Println("========================")

			fmt.Println()

			fmt.Printf(
				"Financial Health: %.0f/100\n",
				report.Score,
			)

			fmt.Println()

			fmt.Println(
				"Status:",
				report.Status,
			)

			fmt.Println()

			fmt.Println(
				"Findings:",
				len(report.Findings),
			)

			for _, item := range report.Findings {

				fmt.Println(
					"-",
					item.Title,
					item.Amount,
				)
			}

			fmt.Println()

			fmt.Println(
				"Actions:",
				len(report.Actions),
			)

			for _, action := range report.Actions {

				fmt.Println(
					"-",
					action.Title,
				)
			}

			fmt.Println()
		},
	}
}
