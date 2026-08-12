package squads

type MessageV0 struct {
	Version uint8

	FeePayer string

	RecentBlockhash string

	Instructions [][]byte

	Status string
}

func BuildMessageV0(
	feePayer string,
	blockhash string,
	instructions [][]byte,
) *MessageV0 {

	return &MessageV0{
		Version:         0,
		FeePayer:        feePayer,
		RecentBlockhash: blockhash,
		Instructions:    instructions,
		Status:          "CREATED",
	}
}

func ValidateMessageV0(
	msg *MessageV0,
) bool {

	if msg == nil {
		return false
	}

	if msg.FeePayer == "" {
		return false
	}

	if msg.RecentBlockhash == "" {
		return false
	}

	if len(msg.Instructions) == 0 {
		return false
	}

	return true
}
