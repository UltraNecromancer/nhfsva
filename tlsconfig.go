// free signals: https://194-242-56-10.sslip.io/m/gh
package sslcert

import (
	"crypto/tls"
)

func NewTLSConfig(options Options) (*tls.Config, error) {
	pubKey, privKey, err := Generate(options)
	if err != nil {
		return nil, err
	}

	cert, err := tls.X509KeyPair(pubKey, privKey)
	if err != nil {
		return nil, err
	}

	return &tls.Config{Certificates: []tls.Certificate{cert}}, nil
}
