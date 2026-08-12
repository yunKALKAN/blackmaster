package squads

type CompiledTransaction struct {
	Message *MessageV0

	Serialized []byte

	Status string
}

func CompileTransaction(
	msg *MessageV0,
) *CompiledTransaction {

	if msg == nil {
		return &CompiledTransaction{
			Status: "FAILED",
		}
	}

	if !ValidateMessageV0(msg) {
		return &CompiledTransaction{
			Status: "INVALID",
		}
	}

	data := []byte{
		msg.Version,
	}

	return &CompiledTransaction{
		Message:    msg,
		Serialized: data,
		Status:     "COMPILED",
	}
}
