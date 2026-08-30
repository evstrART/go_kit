package audit

func Log(msg string, args ...any) {
	log.prepare().Sugar().Infow(msg, args...)
}
