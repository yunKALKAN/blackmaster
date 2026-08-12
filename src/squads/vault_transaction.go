package squads

type VaultTransaction struct {
	Vault string

	Message []byte

	Status string
}

func CreateVaultTransaction(
	vault string,
	message []byte,
) *VaultTransaction {

	return &VaultTransaction{
		Vault:   vault,
		Message: message,
		Status:  "CREATED",
	}
}

func MarkReady(
	tx *VaultTransaction,
) {

	if tx == nil {
		return
	}

	tx.Status = "READY_FOR_EXECUTION"
}
