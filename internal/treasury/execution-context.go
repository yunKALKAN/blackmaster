package treasury

import "time"

// ExecutionContext yürütme bağlamını temsil eder
// Bu bağlam Registry ve Runtime'ten tek bir nesne içinde toplanır
type ExecutionContext struct {
	ContextID    string        `json:"context_id"`
	CreatedAt    time.Time     `json:"created_at"`
	Actor        string        `json:"actor"`
	Chain        string        `json:"chain"`
	Network      string        `json:"network"`
	
	// Configuration (Registry'den)
	Wallet       *Wallet       `json:"wallet"`
	Vault        *Vault        `json:"vault"`
	Policy       *Policy       `json:"policy"`
	
	// Runtime State (Runtime'ten)
	RuntimeState *RuntimeState `json:"runtime_state"`
	
	// Approval
	ApprovalState string        `json:"approval_state"`
	ApprovalStage int           `json:"approval_stage"`
	
	// Execution
	ExecutionID   string        `json:"execution_id"`
	ExecutionStatus string      `json:"execution_status"`
}

// ExecutionContextBuilder yürütme bağlamı oluşturucu
type ExecutionContextBuilder struct {
	registry      *Registry
	runtimeService *RuntimeService
	context       *ExecutionContext
}

// NewExecutionContextBuilder yeni bir yürütme bağlamı oluşturucu oluşturur
func NewExecutionContextBuilder(registry *Registry, runtimeService *RuntimeService) *ExecutionContextBuilder {
	return &ExecutionContextBuilder{
		registry:       registry,
		runtimeService: runtimeService,
		context: &ExecutionContext{
			CreatedAt:       time.Now(),
			ApprovalState:   "REQUESTED",
			ApprovalStage:   0,
			ExecutionStatus: "PENDING",
		},
	}
}

// SetActor aktörü ayarlar
func (b *ExecutionContextBuilder) SetActor(actor string) *ExecutionContextBuilder {
	b.context.Actor = actor
	return b
}

// SetChain zinciri ayarlar
func (b *ExecutionContextBuilder) SetChain(chain string) *ExecutionContextBuilder {
	b.context.Chain = chain
	return b
}

// SetNetwork ağı ayarlar
func (b *ExecutionContextBuilder) SetNetwork(network string) *ExecutionContextBuilder {
	b.context.Network = network
	return b
}

// SetWallet cüzdanı ayarlar
func (b *ExecutionContextBuilder) SetWallet(walletID string) *ExecutionContextBuilder {
	if wallet, ok := b.registry.GetByID(walletID); ok {
		b.context.Wallet = wallet
	}
	return b
}

// SetVault vault'u ayarlar
func (b *ExecutionContextBuilder) SetVault(vaultID string) *ExecutionContextBuilder {
	for _, vault := range b.registry.GetVaults() {
		if vault.ID == vaultID {
			b.context.Vault = vault
			break
		}
	}
	return b
}

// SetPolicy politikayı ayarlar
func (b *ExecutionContextBuilder) SetPolicy(policyID string) *ExecutionContextBuilder {
	for _, policy := range b.registry.GetPolicies() {
		if policy.ID == policyID {
			b.context.Policy = policy
			break
		}
	}
	return b
}

// SetRuntimeState çalışma zamanı durumunu ayarlar
func (b *ExecutionContextBuilder) SetRuntimeState() *ExecutionContextBuilder {
	state := b.runtimeService.GetState()
	b.context.RuntimeState = &state
	return b
}

// SetApprovalState onay durumunu ayarlar
func (b *ExecutionContextBuilder) SetApprovalState(state string) *ExecutionContextBuilder {
	b.context.ApprovalState = state
	return b
}

// SetApprovalStage onay aşamasını ayarlar
func (b *ExecutionContextBuilder) SetApprovalStage(stage int) *ExecutionContextBuilder {
	b.context.ApprovalStage = stage
	return b
}

// SetExecutionID yürütme ID'sini ayarlar
func (b *ExecutionContextBuilder) SetExecutionID(executionID string) *ExecutionContextBuilder {
	b.context.ExecutionID = executionID
	return b
}

// SetExecutionStatus yürütme durumunu ayarlar
func (b *ExecutionContextBuilder) SetExecutionStatus(status string) *ExecutionContextBuilder {
	b.context.ExecutionStatus = status
	return b
}

// Build yürütme bağlamını oluşturur
func (b *ExecutionContextBuilder) Build() (*ExecutionContext, error) {
	if b.context.Actor == "" {
		return nil, &ValidationError{Message: "Actor gerekli"}
	}
	if b.context.Chain == "" {
		return nil, &ValidationError{Message: "Chain gerekli"}
	}
	if b.context.Network == "" {
		return nil, &ValidationError{Message: "Network gerekli"}
	}
	
	b.context.ContextID = generateContextID()
	return b.context, nil
}

// generateContextID benzersiz bağlam ID'si üretir
func generateContextID() string {
	return "CTX-" + time.Now().Format("20060102-150405") + "-" + randomString(8)
}

// ValidationError doğrulama hatası
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}