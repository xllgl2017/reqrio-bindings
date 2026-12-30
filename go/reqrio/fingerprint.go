//go:build cgo

package reqrio

/*
#include <stdint.h>
#include <stdbool.h>
#include <stdlib.h>

#cgo LDFLAGS: -L${SRCDIR}/../ -lreqrio
//-----------------[Fingerprint API]-----------------
extern void *Fingerprint_new(uint16_t rv, uint16_t mv, const char *token);
extern void *Fingerprint_from_builtin(const char *name, bool sec_full, const char *token, char **err);
extern void *Fingerprint_from_idx(size_t idx, const char *auth, const char *path, bool sec_full, char **err);
extern const uint8_t *Fingerprint_get_browser(void *finger, size_t *len);
extern void Fingerprint_add_cipher_suite(void *finger, uint16_t suite);
extern void Fingerprint_add_ext(void *finger, uint16_t ext_typ);
extern void Fingerprint_add_ext_alpn(void *finger, uint16_t ext_typ, const char *alpn);
extern void Fingerprint_add_ext_version(void *finger, uint16_t ext_typ, uint16_t version);
extern void Fingerprint_add_ext_curve(void *finger, uint16_t ext_typ, uint16_t curve);
extern void Fingerprint_add_ext_compress(void *finger, uint16_t ext_typ, uint16_t method);
extern void Fingerprint_add_ext_psk_mode(void *finger, uint16_t ext_typ, uint8_t mode);
extern void Fingerprint_add_ext_padding(void *finger, uint16_t ext_typ, size_t padding);
extern void Fingerprint_add_ext_bytes(void *finger, uint16_t ext_typ, uint8_t *bytes, size_t len);
extern void Fingerprint_add_ext_algorithm(void *finger, uint16_t ext_typ, uint16_t algorithm);
extern void Fingerprint_add_ext_ec_point(void *finger, uint16_t ext_typ, uint8_t ec_point);
extern void Fingerprint_clear_h2_frame(void *finger);
extern void Fingerprint_add_h2_setting(void *finger, uint16_t flag, uint32_t value);
extern void Fingerprint_set_h2_window_size(void *finger, uint32_t size);
extern void Fingerprint_set_h2_priority(void *finger, bool priority, uint8_t weight);
extern void Fingerprint_add_h2_frame(void *finger, uint8_t typ, const uint8_t *data, size_t data_len);
extern void Fingerprint_clean_h3_frame(void *finger);
extern void Fingerprint_add_h3_setting(void *finger, uint64_t flag, uint64_t value);
extern void Fingerprint_add_h3_frame(void *finger, uint64_t typ, const uint8_t *data, size_t data_len);
extern void *Fingerprint_from_ja3(const char *ja3, const char *token, char **err);
extern void *Fingerprint_from_ja4(const char *ja4, const char *token, char **err);
extern void *Fingerprint_from_client_hello(uint8_t *client_hello, size_t len, const char *token, char **err);
extern void *Fingerprint_random(const char *token, char **err);
extern void Fingerprint_drop(void *finger);
extern void char_free(char *);
*/
import "C"
import (
	"errors"
	"unsafe"
)

// Fingerprint represents a TLS fingerprint configuration.
type Fingerprint struct {
	rawPtr unsafe.Pointer
}

func (fingerprint *Fingerprint) BrowserFinger() []byte {
	var length C.size_t
	bytePtr := C.Fingerprint_get_browser(fingerprint.rawPtr, &length)
	if bytePtr == nil {
		return nil
	}
	bytes := C.GoBytes(unsafe.Pointer(bytePtr), C.int(length))
	return bytes
}

// NewFingerprint creates a custom fingerprint.
// rv: record version.
// mv: message version.
// token: auth token.
func NewFingerprint(rv Version, mv Version, token string) Fingerprint {
	var fingerprint Fingerprint
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	fingerprint.rawPtr = C.Fingerprint_new(C.uint16_t(rv), C.uint16_t(mv), cToken)
	return fingerprint
}

// AddCipherSuites appends TLS cipher suites.
// suites: cipher suite list.
func (fingerprint *Fingerprint) AddCipherSuites(suites []CipherSuite) {
	for _, suite := range suites {
		C.Fingerprint_add_cipher_suite(fingerprint.rawPtr, C.uint16_t(suite))
	}
}

// AddExtensionDefault adds a basic extension.
// typ: extension type.
func (fingerprint *Fingerprint) AddExtensionDefault(typ ExtensionType) {
	C.Fingerprint_add_ext(fingerprint.rawPtr, C.uint16_t(typ))
}

// AddExtAlps adds ALPN values to an extension.
// typ: extension type.
// alps: ALPN values.
func (fingerprint *Fingerprint) AddExtAlps(typ ExtensionType, alps []ALPN) {
	for _, alp := range alps {
		cAlpn := C.CString(string(alp))
		C.Fingerprint_add_ext_alpn(fingerprint.rawPtr, C.uint16_t(typ), cAlpn)
		C.free(unsafe.Pointer(cAlpn))
	}
}

// AddExtVersions adds supported TLS versions.
// typ: extension type.
// versions: TLS versions.
func (fingerprint *Fingerprint) AddExtVersions(typ ExtensionType, versions []Version) {
	for _, version := range versions {
		C.Fingerprint_add_ext_version(fingerprint.rawPtr, C.uint16_t(typ), C.uint16_t(version))
	}
}

// AddExtGroups adds supported groups.
// typ: extension type.
// groups: support groups.
func (fingerprint *Fingerprint) AddExtGroups(typ ExtensionType, groups []SupportGroup) {
	for _, group := range groups {
		C.Fingerprint_add_ext_curve(fingerprint.rawPtr, C.uint16_t(typ), C.uint16_t(group))
	}
}

// AddExtCompresses adds compression methods.
// typ: extension type.
// methods: compression methods.
func (fingerprint *Fingerprint) AddExtCompresses(typ ExtensionType, methods []CompressionMethod) {
	for _, method := range methods {
		C.Fingerprint_add_ext_compress(fingerprint.rawPtr, C.uint16_t(typ), C.uint16_t(method))
	}
}

// AddExtPskMode adds the PSK key exchange mode.
// typ: extension type.
// mode: PSK mode.
func (fingerprint *Fingerprint) AddExtPskMode(typ ExtensionType, mode PskMode) {
	C.Fingerprint_add_ext_psk_mode(fingerprint.rawPtr, C.uint16_t(typ), C.uint8_t(mode))
}

// AddExtPadding adds padding to an extension.
// typ: extension type.
// padding: padding length.
func (fingerprint *Fingerprint) AddExtPadding(typ ExtensionType, padding int) {
	C.Fingerprint_add_ext_padding(fingerprint.rawPtr, C.uint16_t(typ), C.size_t(padding))
}

// AddExtBytes appends raw extension bytes.
// typ: extension type.
// bytes: raw extension payload.
func (fingerprint *Fingerprint) AddExtBytes(typ ExtensionType, bytes []byte) {
	dataPtr := (*C.uint8_t)(unsafe.Pointer(&bytes[0]))
	C.Fingerprint_add_ext_bytes(fingerprint.rawPtr, C.uint16_t(typ), dataPtr, C.size_t(len(bytes)))
}

// AddExtAlgorithm adds signature algorithms.
// typ: extension type.
// algorithms: algorithm list.
func (fingerprint *Fingerprint) AddExtAlgorithm(typ ExtensionType, algorithms []Algorithm) {
	for _, algo := range algorithms {
		C.Fingerprint_add_ext_algorithm(fingerprint.rawPtr, C.uint16_t(typ), C.uint16_t(algo))
	}
}

// AddExtEcPoint adds EC point formats.
// typ: extension type.
// points: EC point list.
func (fingerprint *Fingerprint) AddExtEcPoint(typ ExtensionType, points []EcPointFormat) {
	for _, point := range points {
		C.Fingerprint_add_ext_ec_point(fingerprint.rawPtr, C.uint16_t(typ), C.uint8_t(point))
	}
}

// CleanH2 clears all HTTP/2 frames.
func (fingerprint *Fingerprint) CleanH2() {
	C.Fingerprint_clear_h2_frame(fingerprint.rawPtr)
}

// CleanH3 clears all HTTP/3 frames.
func (fingerprint *Fingerprint) CleanH3() {
	C.Fingerprint_clean_h3_frame(fingerprint.rawPtr)
}

// AddH2Setting adds an HTTP/2 setting.
// setting: setting type.
// value: setting value.
func (fingerprint *Fingerprint) AddH2Setting(setting H2SettingType, value uint32) {
	C.Fingerprint_add_h2_setting(fingerprint.rawPtr, C.uint16_t(setting), C.uint32_t(value))
}

// AddH2Frame adds an HTTP/2 frame.
// typ: frame type.
// payload: frame payload bytes.
func (fingerprint *Fingerprint) AddH2Frame(typ H2FrameType, payload []byte) {
	dataPtr := (*C.uint8_t)(unsafe.Pointer(&payload[0]))
	C.Fingerprint_add_h2_frame(fingerprint.rawPtr, C.uint8_t(typ), dataPtr, C.size_t(len(payload)))
}

// SetH2WindowSize sets the HTTP/2 window size.
// size: window size.
func (fingerprint *Fingerprint) SetH2WindowSize(size uint32) {
	C.Fingerprint_set_h2_window_size(fingerprint.rawPtr, C.uint32_t(size))
}

// SetH2Priority sets the HTTP/2 priority.
// priority: whether to enable priority.
// weight: priority weight.
func (fingerprint *Fingerprint) SetH2Priority(priority bool, weight uint8) {
	C.Fingerprint_set_h2_priority(fingerprint.rawPtr, C.bool(priority), C.uint8_t(weight))
}

// AddH3Setting adds an HTTP/3 setting.
// setting: setting type.
// value: setting value.
func (fingerprint *Fingerprint) AddH3Setting(setting H3SettingType, value uint64) {
	C.Fingerprint_add_h3_setting(fingerprint.rawPtr, C.uint64_t(setting), C.uint64_t(value))
}

// AddH3Frame adds an HTTP/3 frame.
// typ: frame type.
// payload: frame payload bytes.
func (fingerprint *Fingerprint) AddH3Frame(typ H3FrameType, payload []byte) {
	dataPtr := (*C.uint8_t)(unsafe.Pointer(&payload[0]))
	C.Fingerprint_add_h3_frame(fingerprint.rawPtr, C.uint64_t(typ), dataPtr, C.size_t(len(payload)))

}

// FromJa3 builds a fingerprint from a JA3 string.
// ja3: JA3 value.
// token: auth token.
func FromJa3(ja3 string, token string) (Fingerprint, error) {
	var fingerprint Fingerprint
	cJa3 := C.CString(ja3)
	defer C.free(unsafe.Pointer(cJa3))
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var errPtr *C.char
	fingerprint.rawPtr = C.Fingerprint_from_ja3(cJa3, cToken, (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}

// FromJa4 builds a fingerprint from a JA4 string.
// ja4: JA4 value.
// token: auth token.
func FromJa4(ja4 string, token string) (Fingerprint, error) {
	var fingerprint Fingerprint
	cJa4 := C.CString(ja4)
	defer C.free(unsafe.Pointer(cJa4))
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var errPtr *C.char
	fingerprint.rawPtr = C.Fingerprint_from_ja4(cJa4, cToken, (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}

// FromBuiltin loads a built-in fingerprint.
// name: fingerprint name.
// secFull: whether to include full sec headers.
// token: auth token.
func FromBuiltin(name string, secFull bool, token string) (Fingerprint, error) {
	var fingerprint Fingerprint
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	var errPtr *C.char
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	fingerprint.rawPtr = C.Fingerprint_from_builtin(cName, C.bool(secFull), cToken, (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}

// FromIdx loads a fingerprint by index.
// idx: fingerprint index.
// secFull: whether to include full sec headers.
// auth: auth token.
func FromIdx(idx int, secFull bool, auth string, path string) (Fingerprint, error) {
	var fingerprint Fingerprint
	cAuth := C.CString(auth)
	defer C.free(unsafe.Pointer(cAuth))
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	var errPtr *C.char
	fingerprint.rawPtr = C.Fingerprint_from_idx(C.size_t(idx), cAuth, cPath, C.bool(secFull), (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}

// FromClientHello builds a fingerprint from ClientHello bytes.
// clientHello: ClientHello payload.
// token: auth token.
func FromClientHello(clientHello []byte, token string) (Fingerprint, error) {
	var fingerprint Fingerprint
	dataPtr := (*C.uint8_t)(unsafe.Pointer(&clientHello[0]))
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var errPtr *C.char
	fingerprint.rawPtr = C.Fingerprint_from_client_hello(dataPtr, C.size_t(len(clientHello)), cToken, (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}

// RandomFingerprint creates a random fingerprint.
// token: auth token.
func RandomFingerprint(token string) (Fingerprint, error) {
	var fingerprint Fingerprint
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var errPtr *C.char
	fingerprint.rawPtr = C.Fingerprint_random(cToken, (**C.char)(unsafe.Pointer(&errPtr)))
	if errPtr != nil {
		defer C.char_free(errPtr)
		return fingerprint, errors.New(C.GoString(errPtr))
	}
	return fingerprint, nil
}
