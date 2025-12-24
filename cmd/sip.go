package cmd

import (
	"fmt"
	"math"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/text/message"
)

// SipReturn holds the results of the SIP calculation.
type SipReturn struct {
	FutureValue    float64
	TotalInvested  float64
	Gains          float64
	ReturnsPercent float64
}

func calculateSipReturn(monthlyAmount float64, annualReturnRate float64, years float64) SipReturn {
	monthlyRate := annualReturnRate / (12 * 100)
	months := years * 12

	futureValue := monthlyAmount * ((math.Pow(1+monthlyRate, months) - 1) / monthlyRate) * (1 + monthlyRate)

	totalInvested := monthlyAmount * months
	gains := futureValue - totalInvested
	returnsPercent := (gains / totalInvested) * 100

	return SipReturn{
		FutureValue:    futureValue,
		TotalInvested:  totalInvested,
		Gains:          gains,
		ReturnsPercent: returnsPercent,
	}
}

func validateInputs(amount, rate, years float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	if amount > 1e9 {
		return fmt.Errorf("amount is unrealistically high")
	}
	if rate <= 0 {
		return fmt.Errorf("rate must be greater than 0")
	}
	if rate > 100 {
		return fmt.Errorf("rate must not exceed 100%%")
	}
	if years <= 0 {
		return fmt.Errorf("years must be greater than 0")
	}
	if years > 100 {
		return fmt.Errorf("years must not exceed 100")
	}
	return nil
}

// sipCmd represents the sip command
var sipCmd = &cobra.Command{
	Use:   "sip",
	Short: "Calculate SIP returns",
	Long:  `Calculate the future value, total invested, gains, and returns percentage for a Systematic Investment Plan (SIP).`,
	Run: func(cmd *cobra.Command, args []string) {
		monthlyAmount, err := cmd.Flags().GetFloat64("amount")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading amount: %v\n", err)
			os.Exit(1)
		}
		annualReturnRate, err := cmd.Flags().GetFloat64("rate")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading rate: %v\n", err)
			os.Exit(1)
		}
		years, err := cmd.Flags().GetFloat64("years")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading years: %v\n", err)
			os.Exit(1)
		}

		if err := validateInputs(monthlyAmount, annualReturnRate, years); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}

		result := calculateSipReturn(monthlyAmount, annualReturnRate, years)

		p := message.NewPrinter(message.MatchLanguage("en"))
		p.Println("\nSIP Calculation Result:")
		p.Printf("Total Invested: %.2f\n", result.TotalInvested)
		p.Printf("Future Value: %.2f\n", result.FutureValue)
		p.Printf("Gains: %.2f\n", result.Gains)
		p.Printf("Returns (%%): %.2f\n", result.ReturnsPercent)
	},
}

func init() {
	rootCmd.AddCommand(sipCmd)

	sipCmd.Flags().Float64P("amount", "a", 0, "Monthly investment amount")
	sipCmd.Flags().Float64P("rate", "r", 0, "Expected annual return rate (in percent)")
	sipCmd.Flags().Float64P("years", "y", 0, "Investment duration in years")

	sipCmd.MarkFlagRequired("amount")
	sipCmd.MarkFlagRequired("rate")
	sipCmd.MarkFlagRequired("years")
}
