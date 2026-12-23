//go:build !unix

package version

// gomemory solo se compila para Unix: Linux (incluido WSL) y macOS. Windows
// nativo se retiró en HCD-135. El identificador no existe a propósito: es el
// mensaje que muestra el compilador en una plataforma sin soporte.
var _ = plataforma_no_soportada_usa_Linux_WSL_o_macOS
