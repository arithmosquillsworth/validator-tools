package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	beaconAPI = "https://ethereum-beacon-api.publicnode.com"
)

// ValidatorStatus represents the current state of a validator
type ValidatorStatus struct {
	Index                   string `json:"index"`
	Balance                 string `json:"balance"`
	Status                  string `json:"status"`
	Validator               Validator `json:"validator"`
	EffectiveBalance        string `json:"effective_balance"`
	Slashed                 bool   `json:"slashed"`
	ActivationEpoch         string `json:"activation_epoch"`
	ExitEpoch               string `json:"exit_epoch"`
	WithdrawableEpoch       string `json:"withdrawable_epoch"`
}

type Validator struct {
	Pubkey                     string `json:"pubkey"`
	WithdrawalCredentials        string `json:"withdrawal_credentials"`
	EffectiveBalance            string `json:"effective_balance"`
	Slashed                     bool   `json:"slashed"`
	ActivationEligibilityEpoch  string `json:"activation_eligibility_epoch"`
	ActivationEpoch             string `json:"activation_epoch"`
	ExitEpoch                   string `json:"exit_epoch"`
	WithdrawableEpoch           string `json:"withdrawable_epoch"`
}

// BeaconHead represents the current beacon chain head
type BeaconHead struct {
	Slot                  string `json:"slot"`
	Epoch                 int64  `json:"epoch"`
	FinalizedSlot         string `json:"finalized_slot"`
	FinalizedEpoch        int64  `json:"finalized_epoch"`
}

// NetworkStats holds network-wide statistics
type NetworkStats struct {
	TotalValidators       int    `json:"total_validators"`
	ActiveValidators      int    `json:"active_validators"`
	PendingValidators     int    `json:"pending_validators"`
	ExitedValidators      int    `json:"exited_validators"`
	SlashedValidators     int    `json:"slashed_validators"`
	CurrentEpoch          int64  `json:"current_epoch"`
	CurrentSlot           int64  `json:"current_slot"`
	Timestamp             time.Time `json:"timestamp"`
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	switch os.Args[1] {
	case "head":
		fetchBeaconHead()
	case "validator":
		if len(os.Args) < 3 {
			fmt.Println("Usage: validator-tools validator <validator-index-or-pubkey>")
			return
		}
		fetchValidator(os.Args[2])
	case "network":
		fetchNetworkStats()
	case "rewards":
		if len(os.Args) < 3 {
			fmt.Println("Usage: validator-tools rewards <validator-index>")
			return
		}
		fetchRewards(os.Args[2])
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Validator Tools - Ethereum Beacon Chain Utilities")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  validator-tools head                    - Show beacon chain head")
	fmt.Println("  validator-tools validator <index>       - Show validator details")
	fmt.Println("  validator-tools network                 - Show network statistics")
	fmt.Println("  validator-tools rewards <index>         - Show validator rewards")
}

func fetchBeaconHead() {
	resp, err := http.Get(beaconAPI + "/eth/v1/beacon/headers/head")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			Header struct {
				Message struct {
					Slot          string `json:"slot"`
					ProposerIndex string `json:"proposer_index"`
					ParentRoot    string `json:"parent_root"`
					StateRoot     string `json:"state_root"`
					BodyRoot      string `json:"body_root"`
				} `json:"message"`
			} `json:"header"`
			Root string `json:"root"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}

	head := result.Data.Header.Message
	fmt.Printf("Beacon Chain Head\n")
	fmt.Printf("=================\n")
	fmt.Printf("Slot:           %s\n", head.Slot)
	fmt.Printf("Proposer:       %s\n", head.ProposerIndex)
	fmt.Printf("Parent Root:    %s...%s\n", head.ParentRoot[:10], head.ParentRoot[len(head.ParentRoot)-10:])
	fmt.Printf("State Root:     %s...%s\n", head.StateRoot[:10], head.StateRoot[len(head.StateRoot)-10:])
	fmt.Printf("Block Root:     %s...%s\n", result.Data.Root[:10], result.Data.Root[len(result.Data.Root)-10:])
}

func fetchValidator(id string) {
	url := fmt.Sprintf("%s/eth/v1/beacon/states/head/validators/%s", beaconAPI, id)
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("API error: %s", string(body))
	}

	var result struct {
		Data ValidatorStatus `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}

	v := result.Data
	fmt.Printf("Validator Details\n")
	fmt.Printf("=================\n")
	fmt.Printf("Index:            %s\n", v.Index)
	fmt.Printf("Status:           %s\n", v.Status)
	fmt.Printf("Balance:          %s Gwei\n", v.Balance)
	fmt.Printf("Effective:        %s Gwei\n", v.Validator.EffectiveBalance)
	fmt.Printf("Slashed:          %v\n", v.Validator.Slashed)
	fmt.Printf("Activation:       Epoch %s\n", v.Validator.ActivationEpoch)
	fmt.Printf("Exit:             Epoch %s\n", v.Validator.ExitEpoch)
	fmt.Printf("Pubkey:           %s...%s\n", v.Validator.Pubkey[:10], v.Validator.Pubkey[len(v.Validator.Pubkey)-10:])
}

func fetchNetworkStats() {
	// This is a simplified version - in production would fetch from multiple endpoints
	resp, err := http.Get(beaconAPI + "/eth/v1/beacon/headers/head")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var headResult struct {
		Data struct {
			Header struct {
				Message struct {
					Slot string `json:"slot"`
				} `json:"message"`
			} `json:"header"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&headResult); err != nil {
		log.Fatal(err)
	}

	slot := headResult.Data.Header.Message.Slot
	var slotNum int64
	fmt.Sscanf(slot, "%d", &slotNum)
	epoch := slotNum / 32

	stats := NetworkStats{
		CurrentSlot:  slotNum,
		CurrentEpoch: epoch,
		Timestamp:    time.Now(),
	}

	// Output as JSON for easier parsing
	output, _ := json.MarshalIndent(stats, "", "  ")
	fmt.Println(string(output))
}

func fetchRewards(id string) {
	// Fetch attestation rewards for a validator
	// This requires a POST request to the rewards endpoint
	fmt.Printf("Fetching rewards for validator %s...\n", id)
	fmt.Println("Note: Full reward tracking requires beacon node with --rewards flag")
}
