package main

import (
	"fmt"
	"os"

	"github.com/mucize/mios/internal/app"
	"github.com/mucize/mios/internal/blockchain"
	"github.com/mucize/mios/internal/cli/chain"
	"github.com/mucize/mios/internal/cli/payment"
	"github.com/mucize/mios/internal/cli/receipt"
	"github.com/mucize/mios/internal/cli/treasury"
	"github.com/mucize/mios/internal/cli/wallet"
	paymentdomain "github.com/mucize/mios/internal/payment"
	proposaldomain "github.com/mucize/mios/internal/proposal"
	receiptdomain "github.com/mucize/mios/internal/receipt"
	treasurydomain "github.com/mucize/mios/internal/treasury"
)

const Version = "0.7.0"

func banner() {
	fmt.Println("======================================")
	fmt.Println("        BLACKMASTER / MIOS")
	fmt.Println("======================================")
	fmt.Println("Version :", Version)
	fmt.Println()
}

func main() {
	_ = app.New()
	banner()

	// CLI argÃƒÂ¼manlarÃ„Â±nÃ„Â± kontrol et
	if len(os.Args) < 2 {
		fmt.Println("KullanÃ„Â±m: mios <komut>")
		fmt.Println("Komutlar:")
		fmt.Println("  wallet list - CÃƒÂ¼zdanlarÃ„Â± listele")
		fmt.Println("  chain status - Blockchain durumunu gÃƒÂ¶ster")
		fmt.Println("  treasury status - Treasury durumunu gÃƒÂ¶ster")
		fmt.Println("  payment build - Payment planÃ„Â± oluÃ…Å¸tur")
		fmt.Println("  payment propose - Payment proposal oluÃ…Å¸tur")
		fmt.Println("  payment execute --broadcast - Payment execute (broadcast)")
		fmt.Println("  payment execute - Payment execute (dry-run)")
		fmt.Println("  payment verify <signature> - Payment doÃ„Å¸rula")
		fmt.Println("  payment receipt - Payment receipt oluÃ…Å¸tur")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "wallet":
		if len(os.Args) < 3 {
			fmt.Println("KullanÃ„Â±m: mios wallet <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  list - CÃƒÂ¼zdanlarÃ„Â± listele")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "list" {
			cmd := wallet.NewListCommand()
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else {
			fmt.Println("Bilinmeyen sub-komut:", subCommand)
			os.Exit(1)
		}

	case "chain":
		if len(os.Args) < 3 {
			fmt.Println("KullanÃ„Â±m: mios chain <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  status - Blockchain durumunu gÃƒÂ¶ster")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "status" {
			// Blockchain client oluÃ…Å¸tur
			cfg := &blockchain.Config{
				RPCURL:  "https://api.devnet.solana.com",
				Network: "devnet",
				Timeout: 30,
			}

			// Metrics Ã…Å¸u an iÃƒÂ§in nil
			var blockchainMetrics *blockchain.BlockchainMetrics

			client, err := blockchain.NewClient(cfg, blockchainMetrics)
			if err != nil {
				fmt.Println("Blockchain client oluÃ…Å¸turma hatasÃ„Â±:", err)
				os.Exit(1)
			}
			defer client.Close()

			cmd := chain.NewStatusCommand(client)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else {
			fmt.Println("Bilinmeyen sub-komut:", subCommand)
			os.Exit(1)
		}

	case "treasury":
		if len(os.Args) < 3 {
			fmt.Println("KullanÃ„Â±m: mios treasury <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  status - Treasury durumunu gÃƒÂ¶ster")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "status" {
			// Treasury servisi oluÃ…Å¸tur
			treasuryService := treasurydomain.NewService()

			cmd := treasury.NewStatusCommand(treasuryService)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else {
			fmt.Println("Bilinmeyen sub-komut:", subCommand)
			os.Exit(1)
		}

	case "payment":
		if len(os.Args) < 3 {
			fmt.Println("KullanÃ„Â±m: mios payment <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  build - Payment planÃ„Â± oluÃ…Å¸tur")
			fmt.Println("  propose - Payment proposal oluÃ…Å¸tur")
			fmt.Println("  execute --broadcast - Payment execute (broadcast)")
			fmt.Println("  execute - Payment execute (dry-run)")
			fmt.Println("  verify <signature> - Payment doÃ„Å¸rula")
			fmt.Println("  receipt - Payment receipt oluÃ…Å¸tur")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "build" {
			// Payment builder oluÃ…Å¸tur
			paymentBuilder := paymentdomain.NewBuilder()

			cmd := payment.NewBuildCommand(paymentBuilder)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "propose" {
			// Payment builder oluÃ…Å¸tur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluÃ…Å¸tur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Validator oluÃ…Å¸tur
			validator := proposaldomain.NewValidator()

			cmd := payment.NewProposeCommand(paymentBuilder, proposalBuilder, validator)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "execute" {
			// --broadcast flag kontrolÃƒÂ¼
			broadcast := false
			if len(os.Args) >= 4 && os.Args[3] == "--broadcast" {
				broadcast = true
			}

			// Payment builder oluÃ…Å¸tur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluÃ…Å¸tur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Execute service oluÃ…Å¸tur
			executeService := paymentdomain.NewExecuteService()

			cmd := payment.NewExecuteCommand(paymentBuilder, proposalBuilder, executeService)
			if err := cmd.Execute(broadcast); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "receipt" {
			// Payment builder oluÃ…Å¸tur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluÃ…Å¸tur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Execute service oluÃ…Å¸tur
			executeService := paymentdomain.NewExecuteService()
			// Receipt builder oluÃ…Å¸tur
			receiptBuilder := receiptdomain.NewReceiptBuilder()

			cmd := receipt.NewReceiptCommand(paymentBuilder, proposalBuilder, executeService, receiptBuilder)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "verify" {
			if len(os.Args) < 4 {
				fmt.Println("KullanÃ„Â±m: mios payment verify <signature>")
				os.Exit(1)
			}

			signature := os.Args[3]

			// Verify servisi oluÃ…Å¸tur
			verifyService := paymentdomain.NewVerifyService()

			result, err := verifyService.Verify(signature)
			if err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}

			fmt.Println("Payment Verify")
			fmt.Println()
			fmt.Printf("Signature     : %s\n", signature)
			fmt.Printf("Status        : %s\n", result.Status)
			fmt.Printf("Receipt Match : %t\n", result.ReceiptMatch)
			fmt.Printf("Audit Match   : %t\n", result.AuditMatch)
			fmt.Println()
			if result.Status == "PASS" {
				fmt.Println("Ã¢Å“â€œ Verification PASSED")
			} else {
				fmt.Println("Ã¢Å“â€” Verification FAILED")
			}
		} else {
			fmt.Println("Bilinmeyen sub-komut:", subCommand)
			os.Exit(1)
		}

	default:
		fmt.Println("Bilinmeyen komut:", command)
		os.Exit(1)
	}
}
