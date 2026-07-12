package elasticsearch

func CheckConnection() bool {
	if Client == nil {
		return false
	}
	_, err := Client.Info()
	return err == nil
}
