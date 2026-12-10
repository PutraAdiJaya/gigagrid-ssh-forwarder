//go:build darwin

package keychain

/*
#cgo LDFLAGS: -framework Security -framework Foundation
#include <Security/Security.h>
#include <stdlib.h>

static OSStatus keychain_add(const char* service, const char* account, const void* password, size_t passwordLen) {
    return SecKeychainAddGenericPassword(
        NULL,
        strlen(service), service,
        strlen(account), account,
        passwordLen, password,
        NULL
    );
}

static OSStatus keychain_find(const char* service, const char* account, void** password, uint32_t* passwordLen) {
    return SecKeychainFindGenericPassword(
        NULL,
        strlen(service), service,
        strlen(account), account,
        passwordLen, password,
        NULL
    );
}

static OSStatus keychain_delete(const char* service, const char* account) {
    SecKeychainItemRef item = NULL;
    OSStatus status = SecKeychainFindGenericPassword(
        NULL,
        strlen(service), service,
        strlen(account), account,
        NULL, NULL,
        &item
    );
    if (status == errSecSuccess && item != NULL) {
        status = SecKeychainItemDelete(item);
        CFRelease(item);
    }
    return status;
}

static void keychain_free(void* ptr) {
    SecKeychainItemFreeContent(NULL, ptr);
}
*/
import "C"
import (
	"errors"
	"unsafe"
)

type macOSKeychain struct{}

func New() (Keychain, error) {
	return newMacOSKeychain()
}

func newMacOSKeychain() (*macOSKeychain, error) {
	return &macOSKeychain{}, nil
}

func (k *macOSKeychain) Set(key, value string) error {
	k.Delete(key)

	cService := C.CString(serviceName)
	defer C.free(unsafe.Pointer(cService))

	cAccount := C.CString(key)
	defer C.free(unsafe.Pointer(cAccount))

	cPassword := C.CString(value)
	defer C.free(unsafe.Pointer(cPassword))

	status := C.keychain_add(cService, cAccount, unsafe.Pointer(cPassword), C.size_t(len(value)))
	if status != C.errSecSuccess {
		return errors.New("failed to store in keychain")
	}
	return nil
}

func (k *macOSKeychain) Get(key string) (string, error) {
	cService := C.CString(serviceName)
	defer C.free(unsafe.Pointer(cService))

	cAccount := C.CString(key)
	defer C.free(unsafe.Pointer(cAccount))

	var passwordData unsafe.Pointer
	var passwordLen C.uint32_t

	status := C.keychain_find(cService, cAccount, &passwordData, &passwordLen)
	if status != C.errSecSuccess {
		return "", errors.New("not found in keychain")
	}
	defer C.keychain_free(passwordData)

	password := C.GoStringN((*C.char)(passwordData), C.int(passwordLen))
	return password, nil
}

func (k *macOSKeychain) Delete(key string) error {
	cService := C.CString(serviceName)
	defer C.free(unsafe.Pointer(cService))

	cAccount := C.CString(key)
	defer C.free(unsafe.Pointer(cAccount))

	status := C.keychain_delete(cService, cAccount)
	if status != C.errSecSuccess && status != C.errSecItemNotFound {
		return errors.New("failed to delete from keychain")
	}
	return nil
}
