package signatures

func init() {
	signaturesCmd.AddCommand(signaturesCmd)

	signaturesSignFileCmd.Flags().String("priv-key-path"
}
