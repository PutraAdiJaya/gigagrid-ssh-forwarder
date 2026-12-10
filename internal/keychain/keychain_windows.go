//go:build windows

package keychain

import (
	"syscall"
	"unsafe"
)

var (
	advapi32                = syscall.NewLazyDLL("advapi32.dll")
	credWriteW              = advapi32.NewProc("CredWriteW")
	credReadW               = advapi32.NewProc("CredReadW")
	credDeleteW             = advapi32.NewProc("CredDeleteW")
	credFree                = advapi32.NewProc("CredFree")
	credTypeGeneric         = uint32(1)
	credPersistLocalMachine = uint32(2)
)

type windowsKeychain struct{}

type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        uint64
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func New() (Keychain, error) {
	return newWindowsKeychain()
}

func newWindowsKeychain() (*windowsKeychain, error) {
	return &windowsKeychain{}, nil
}

func (k *windowsKeychain) Set(key, value string) error {
	targetName, _ := syscall.UTF16PtrFromString(serviceName + ":" + key)
	valueBytes := []byte(value)

	cred := credential{
		Type:               credTypeGeneric,
		TargetName:         targetName,
		CredentialBlobSize: uint32(len(valueBytes)),
		CredentialBlob:     &valueBytes[0],
		Persist:            credPersistLocalMachine,
	}

	ret, _, err := credWriteW.Call(
		uintptr(unsafe.Pointer(&cred)),
		0,
	)

	if ret == 0 {
		return err
	}
	return nil
}

func (k *windowsKeychain) Get(key string) (string, error) {
	targetName, _ := syscall.UTF16PtrFromString(serviceName + ":" + key)
	var credPtr *credential

	ret, _, err := credReadW.Call(
		uintptr(unsafe.Pointer(targetName)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)

	if ret == 0 {
		return "", err
	}
	defer credFree.Call(uintptr(unsafe.Pointer(credPtr)))

	blob := make([]byte, credPtr.CredentialBlobSize)
	src := unsafe.Slice(credPtr.CredentialBlob, credPtr.CredentialBlobSize)
	copy(blob, src)

	return string(blob), nil
}

func (k *windowsKeychain) Delete(key string) error {
	targetName, _ := syscall.UTF16PtrFromString(serviceName + ":" + key)

	ret, _, err := credDeleteW.Call(
		uintptr(unsafe.Pointer(targetName)),
		uintptr(credTypeGeneric),
		0,
	)

	if ret == 0 {
		return err
	}
	return nil
}
