package main

import (
"fmt"
"log"

"github.com/Obi1Web3/stellar-agent-gate/internal/gate"
"github.com/stellar/go-stellar-sdk/keypair"
)

func main() {
fmt.Println("=== Stellar Agent Gate: Sybil-Protected x402 Settlement Demo ===")

sponsor, err := keypair.Random()
if err != nil {
log.Fatal(err)
}
agent, err := keypair.Random()
if err != nil {
log.Fatal(err)
}

fmt.Printf("Sponsor Public Key : %s\n", sponsor.Address())
fmt.Printf("Agent Public Key   : %s\n", agent.Address())

fmt.Println("Funding Sponsor & Agent via Stellar Testnet Friendbot...")
if err := gate.FundTestnetAccount(sponsor.Address()); err != nil {
log.Fatal(err)
}
if err := gate.FundTestnetAccount(agent.Address()); err != nil {
log.Fatal(err)
}

escrow := gate.NewEscrowGate(sponsor)
nullifier := gate.ComputeNullifier("agent-seed-001", "stellar-full-orbit-2026")

claim := gate.AgentClaim{
AgentDID:      "did:stellar:" + agent.Address()[:12],
Destination:   agent.Address(),
NullifierHash: nullifier,
AmountXLM:     "25.0000000",
}

txHash, err := escrow.SettleVerifiedClaim(claim)
if err != nil {
log.Fatal(err)
}
fmt.Printf("[PASS] Settlement Confirmed! Testnet Tx Hash: %s\n", txHash)
fmt.Printf("Explorer URL: https://stellar.expert/explorer/testnet/tx/%s\n", txHash)

// Verify Sybil replay protection blocks duplicate claim
if _, replayErr := escrow.SettleVerifiedClaim(claim); replayErr != nil {
fmt.Printf("[PASS] Replay Blocked: %v\n", replayErr)
}
}