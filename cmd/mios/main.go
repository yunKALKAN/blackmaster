package main

import (
	"fmt"
	"os"

	"github.com/mucize/mios/internal/app"
	"github.com/mucize/mios/internal/blockchain"
	"github.com/mucize/mios/internal/cli/chain"
	clipayment "github.com/mucize/mios/internal/cli/payment"
	"github.com/mucize/mios/internal/cli/receipt"
	"github.com/mucize/mios/internal/cli/treasury"
	"github.com/mucize/mios/internal/cli/wallet"
	"github.com/mucize/mios/internal/config"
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

	// CLI argümanlarını kontrol et
	if len(os.Args) < 2 {
		banner()
		fmt.Println("Kullanım: mios <komut>")
		fmt.Println("Komutlar:")
		fmt.Println("  version - Versiyon bilgisi")
		fmt.Println("  wallet list - Cüzdanları listele")
		fmt.Println("  chain status - Blockchain durumunu göster")
		fmt.Println("  treasury status - Treasury durumunu göster")
		fmt.Println("  payment build - Payment planı oluştur")
		fmt.Println("  payment propose - Payment proposal oluştur")
		fmt.Println("  payment execute --broadcast - Payment execute (broadcast)")
		fmt.Println("  payment execute - Payment execute (dry-run)")
		fmt.Println("  payment verify <signature> - Payment doğrula")
		fmt.Println("  payment receipt - Payment receipt oluştur")
		os.Exit(1)
	}

	command := os.Args[1]

	if command == "version" || command == "--version" || command == "-v" {
		fmt.Println(Version)
		os.Exit(0)
	}

	banner()

	switch command {
	case "wallet":
		if len(os.Args) < 3 {
			fmt.Println("Kullanım: mios wallet <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  list - Cüzdanları listele")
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
			fmt.Println("Kullanım: mios chain <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  status - Blockchain durumunu göster")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "status" {
			// Blockchain client oluştur
			cfg := &blockchain.Config{
				RPCURL:  config.GetRPCURL(),
				Network: config.GetNetwork(),
				Timeout: 30,
			}

			// Metrics şu an için nil
			var blockchainMetrics *blockchain.BlockchainMetrics

			client, err := blockchain.NewClient(cfg, blockchainMetrics)
			if err != nil {
				fmt.Println("Blockchain client oluşturma hatası:", err)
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
			fmt.Println("Kullanım: mios treasury <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  status - Treasury durumunu göster")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "status" {
			// Treasury servisi oluştur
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
			fmt.Println("Kullanım: mios payment <sub-komut>")
			fmt.Println("Sub-komutlar:")
			fmt.Println("  build - Payment planı oluştur")
			fmt.Println("  propose - Payment proposal oluştur")
			fmt.Println("  execute --broadcast - Payment execute (broadcast)")
			fmt.Println("  execute - Payment execute (dry-run)")
			fmt.Println("  verify <signature> - Payment doğrula")
			fmt.Println("  receipt - Payment receipt oluştur")
			os.Exit(1)
		}

		subCommand := os.Args[2]
		if subCommand == "build" {
			// Payment builder oluştur
			paymentBuilder := paymentdomain.NewBuilder()

			cmd := clipayment.NewBuildCommand(paymentBuilder)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "propose" {
			// Payment builder oluştur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluştur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Validator oluştur
			validator := proposaldomain.NewValidator()

			cmd := clipayment.NewProposeCommand(paymentBuilder, proposalBuilder, validator)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "execute" {
			// --broadcast flag kontrolü
			broadcast := false
			if len(os.Args) >= 4 && os.Args[3] == "--broadcast" {
				broadcast = true
			}

			// Payment builder oluştur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluştur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Execute service oluştur
			executeService := paymentdomain.NewExecuteService()

			cmd := clipayment.NewExecuteCommand(paymentBuilder, proposalBuilder, executeService)
			if err := cmd.Execute(broadcast); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "receipt" {
			// Payment builder oluştur
			paymentBuilder := paymentdomain.NewBuilder()
			// Proposal builder oluştur
			proposalBuilder := proposaldomain.NewProposalBuilder()
			// Execute service oluştur
			executeService := paymentdomain.NewExecuteService()
			// Receipt builder oluştur
			receiptBuilder := receiptdomain.NewReceiptBuilder()

			cmd := receipt.NewReceiptCommand(paymentBuilder, proposalBuilder, executeService, receiptBuilder)
			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				os.Exit(1)
			}
		} else if subCommand == "verify" {
			if len(os.Args) < 4 {
				fmt.Println("Kullanım: mios payment verify <signature>")
				os.Exit(1)
			}

			signature := os.Args[3]

			// Verify servisi oluştur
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
				fmt.Println("Verification PASSED")
			} else {
				fmt.Println("Verification FAILED")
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
