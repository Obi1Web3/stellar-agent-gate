package gate

import (
"crypto/sha256"
"encoding/hex"
"errors"
"fmt"
"io"
"net/http"
"sync"

"github.com/stellar/go-stellar-sdk/clients/horizonclient"
"github.com/stellar/go-stellar-sdk/keypair"
"github.com/stellar/go-stellar-sdk/network"
"github.com/stellar/go-stellar-sdk/txnbuild"
)

type AgentClaim struct {
AgentDID      string
Destination   string
NullifierHash string
AmountXLM     string
}

type EscrowGate struct {
mu              sync.Mutex
sponsorKP       *keypair.Full
spentNullifiers map[string]string
client          *horizonclient.Client
}

func NewEscrowGate(sponsorKP *keypair.Full) *EscrowGate {
return &EscrowGate{
sponsorKP:       sponsorKP,
spentNullifiers: make(map[string]string),
client:          horizonclient.DefaultTestNetClient,
}
}

func ComputeNullifier(agentSecret, scopeID string) string {
sum := sha256.Sum256([]byte("stellar-x402-gate|" + scopeID + "|" + agentSecret))
return hex.EncodeToString(sum[:])
}

func FundTestnetAccount(address string) error {
resp, err := http.Get("https://friendbot.stellar.org/?addr=" + address)
if err != nil {
return err
}
defer resp.Body.Close()
if resp.StatusCode >= 300 {
body, _ := io.ReadAll(resp.Body)
return fmt.Errorf("friendbot failed (%d): %s", resp.StatusCode, string(body))
}
return nil
}

func (g *EscrowGate) SettleVerifiedClaim(claim AgentClaim) (string, error) {
g.mu.Lock()
defer g.mu.Unlock()

if claim.NullifierHash == "" || claim.Destination == "" {
return "", errors.New("missing nullifier hash or destination address")
}
if prevAgent, spent := g.spentNullifiers[claim.NullifierHash]; spent {
return "", fmt.Errorf("sybil replay blocked: nullifier already consumed by %s", prevAgent)
}

sourceAccount, err := g.client.AccountDetail(horizonclient.AccountRequest{
AccountID: g.sponsorKP.Address(),
})
if err != nil {
return "", fmt.Errorf("load sponsor account: %w", err)
}

tx, err := txnbuild.NewTransaction(
txnbuild.TransactionParams{
SourceAccount:        &sourceAccount,
IncrementSequenceNum: true,
Operations: []txnbuild.Operation{
&txnbuild.Payment{
Destination: claim.Destination,
Amount:      claim.AmountXLM,
Asset:       txnbuild.NativeAsset{},
},
},
BaseFee:       txnbuild.MinBaseFee,
Memo:          txnbuild.MemoText("x402:" + claim.NullifierHash[:16]),
Preconditions: txnbuild.Preconditions{TimeBounds: txnbuild.NewTimeout(60)},
},
)
if err != nil {
return "", fmt.Errorf("build tx: %w", err)
}

signedTx, err := tx.Sign(network.TestNetworkPassphrase, g.sponsorKP)
if err != nil {
return "", fmt.Errorf("sign tx: %w", err)
}

resp, err := g.client.SubmitTransaction(signedTx)
if err != nil {
return "", fmt.Errorf("submit tx: %w", err)
}

g.spentNullifiers[claim.NullifierHash] = claim.AgentDID
return resp.Hash, nil
}