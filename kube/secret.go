package kube

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"text/template"
	"time"
)

// secretFuncs — Secret
//
// Domain: secret
//
// Read what a Secret holds without handing its data around: when the
// certificate in a TLS Secret expires.
func secretFuncs() template.FuncMap {
	return template.FuncMap{
		"tlsSecretNotAfter": TLSSecretNotAfter,
	}
}

// TLSSecretNotAfter returns when the certificate in a TLS Secret's tls.crt
// expires, as RFC 3339 in UTC: the first certificate, the server's own when
// tls.crt holds a chain. "" when the Secret has no tls.crt; an error when it
// isn't a PEM certificate. Works for any Secret that holds one, cert-manager's
// or not.
//
// Keywords: secret, tls, certificate, x509, expiry, notAfter, cert-manager
//
// Example:
//
//	{{ tlsSecretNotAfter .tlsSecret }}  → "2030-01-01T00:00:00Z"
func TLSSecretNotAfter(secret interface{}) (string, error) {
	raw, _ := nested(object(secret), "data", "tls.crt").(string)
	if raw == "" {
		return "", nil
	}
	pemBytes, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", errors.New("tls.crt: not base64")
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil || block.Type != "CERTIFICATE" {
		return "", errors.New("tls.crt: no PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	return cert.NotAfter.UTC().Format(time.RFC3339), nil
}
