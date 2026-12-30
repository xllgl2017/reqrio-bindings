//
// Created by XLX on 2026/5/15.
//

#include "Fingerprint.h"

#include <QJsonDocument>


Fingerprint::Fingerprint(FingerInner *raw, QObject *parent) : QObject(parent) {
    this->raw_ptr = raw;
}

Fingerprint::Fingerprint(const Version rv, const Version mv, const QString &token, QObject *parent) : QObject(parent) {
    this->raw_ptr = Fingerprint_new(rv, mv, token.toUtf8());
}

Fingerprint *Fingerprint::fromBuiltin(const QString &name, const bool sec_full, const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_from_builtin(name.toUtf8(), sec_full, token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}


Fingerprint *Fingerprint::fromIdx(const size_t idx, const QString &auth, const QString &path, const bool sec_full,
                                  QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_from_idx(idx, auth.toUtf8(), path.toUtf8(), sec_full, &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

Fingerprint *Fingerprint::fromIdx(const size_t idx, const QString &auth, const bool sec_full, QObject *parent) {
    return fromIdx(idx, auth, ".", sec_full, parent);
}


Fingerprint *Fingerprint::fromJa3(const QString &ja3, const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_from_ja3(ja3.toUtf8(), token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

Fingerprint *Fingerprint::fromJa4(const QString &ja4, const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_from_ja4(ja4.toUtf8(), token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

Fingerprint *Fingerprint::random(const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_random(token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

FingerInner *Fingerprint::take() {
    FingerInner *raw = this->raw_ptr;
    this->raw_ptr = nullptr;
    return raw;
}

Fingerprint *Fingerprint::fromClientHello(const QByteArray &bs, const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto ptr = reinterpret_cast<const uint8_t *>(bs.constData());
    const auto raw = Fingerprint_from_client_hello(ptr, bs.length(), token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

Fingerprint *Fingerprint::fromCustom(const QJsonObject &custom, const QString &token, QObject *parent) {
    char *err = nullptr;
    const auto raw = Fingerprint_custom(QJsonDocument(custom).toJson(), token.toUtf8(), &err);
    util::check_err(err);
    return new Fingerprint(raw, parent);
}

QByteArray Fingerprint::browserFinger() const {
    size_t len = 0;
    auto ptr = Fingerprint_get_browser(this->raw_ptr, &len);
    if (!ptr) {
        return QByteArray::fromRawData(reinterpret_cast<const char *>(ptr), static_cast<int>(len));
    }
    return {};
}

void Fingerprint::addCipherSuite(const uint16_t suite) const {
    Fingerprint_add_cipher_suite(this->raw_ptr, suite);
}

void Fingerprint::addCipherSuites(const QVector<uint16_t> &suites) const {
    for (const uint16_t &suite: suites) {
        this->addCipherSuite(suite);
    }
}

void Fingerprint::addExtension(const uint16_t typ) const {
    Fingerprint_add_ext(this->raw_ptr, typ);
}


void Fingerprint::addExtensionALPN(const uint16_t typ, const QVector<QString> &alps) const {
    for (const auto &alpn: alps) {
        Fingerprint_add_ext_alpn(this->raw_ptr, typ, alpn.toUtf8());
    }
}

void Fingerprint::addExtensionGroup(const uint16_t typ, const QVector<uint16_t> &groups) const {
    for (const auto &group: groups) {
        Fingerprint_add_ext_curve(this->raw_ptr, typ, group);
    }
}


void Fingerprint::addExtensionCompress(const uint16_t typ, const QVector<uint16_t> &methods) const {
    for (const auto &method: methods) {
        Fingerprint_add_ext_compress(this->raw_ptr, typ, method);
    }
}

void Fingerprint::addExtensionEcPoint(const uint16_t typ, const QVector<uint8_t> &points) const {
    for (const auto &point: points) {
        Fingerprint_add_ext_ec_point(this->raw_ptr, typ, point);
    }
}

void Fingerprint::addExtensionAlgorithm(const uint16_t typ, const QVector<uint16_t> &algorithms) const {
    for (const auto &algorithm: algorithms) {
        Fingerprint_add_ext_algorithm(this->raw_ptr, typ, algorithm);
    }
}

void Fingerprint::addExtension(const uint16_t typ, const QByteArray &bytes) const {
    const auto raw = reinterpret_cast<const uint8_t *>(bytes.constData());
    Fingerprint_add_ext_bytes(this->raw_ptr, typ, raw, bytes.length());
}

void Fingerprint::addExtensionPadding(const uint16_t typ, const size_t padding) const {
    Fingerprint_add_ext_padding(this->raw_ptr, typ, padding);
}

void Fingerprint::clearH2Frame() const {
    Fingerprint_clear_h2_frame(this->raw_ptr);
}

void Fingerprint::addH2Setting(const uint16_t flag, const uint32_t value) const {
    Fingerprint_add_h2_setting(this->raw_ptr, flag, value);
}

void Fingerprint::setH2WindowSize(const uint32_t value) const {
    Fingerprint_set_h2_window_size(this->raw_ptr, value);
}

void Fingerprint::setH2Priority(const bool priority, const uint8_t weight) const {
    Fingerprint_set_h2_priority(this->raw_ptr, priority, weight);
}

void Fingerprint::clearH3Frame() const {
    Fingerprint_clean_h3_frame(this->raw_ptr);
}

void Fingerprint::addH3Setting(const uint64_t flag, const uint64_t value) const {
    Fingerprint_add_h3_setting(this->raw_ptr, flag, value);
}

void Fingerprint::addH3Frame(const uint64_t typ, QByteArray data) const {
    Fingerprint_add_h3_frame(this->raw_ptr, typ, reinterpret_cast<uint8_t *>(data.data()), data.length());
}


void Fingerprint::addExtensionVersion(const uint16_t typ, const QVector<uint16_t> &versions) const {
    for (const auto &version: versions) {
        Fingerprint_add_ext_version(this->raw_ptr, typ, version);
    }
}

Fingerprint::~Fingerprint() {
    if (this->raw_ptr == nullptr)return;
    Fingerprint_drop(this->raw_ptr);
    this->raw_ptr = nullptr;
}
