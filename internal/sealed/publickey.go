package sealed

import _ "embed"

// defaultPublicKeyPEM contains the bundled sealed-secrets public key.
//
//go:embed sealed-secrets-public.pem
var defaultPublicKeyPEM []byte
