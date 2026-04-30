package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/signing-keys */
public suspend fun URLSigningKeysApi.listUrlSigningKeys(
    limit: Int?,
    page: Int?
): ListSigningKeysResponse {
    return this.listUrlSigningKeys(limit = limit, page = page, options = RequestOptions())
}

/** GET /video/v1/signing-keys */
public suspend fun URLSigningKeysApi.listUrlSigningKeysWithResponse(
    limit: Int?,
    page: Int?
): Pair<ListSigningKeysResponse, Response> {
    return this.listUrlSigningKeysWithResponse(limit = limit, page = page, options = RequestOptions())
}

/** POST /video/v1/signing-keys */
public suspend fun URLSigningKeysApi.createUrlSigningKey(): SigningKeyCreateResponse {
    return this.createUrlSigningKey(options = RequestOptions())
}

/** POST /video/v1/signing-keys */
public suspend fun URLSigningKeysApi.createUrlSigningKeyWithResponse(): Pair<SigningKeyCreateResponse, Response> {
    return this.createUrlSigningKeyWithResponse(options = RequestOptions())
}

/** GET /video/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun URLSigningKeysApi.getUrlSigningKey(
    SIGNINGKEYID: String
): SigningKeyResponse {
    return this.getUrlSigningKey(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** GET /video/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun URLSigningKeysApi.getUrlSigningKeyWithResponse(
    SIGNINGKEYID: String
): Pair<SigningKeyResponse, Response> {
    return this.getUrlSigningKeyWithResponse(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** DELETE /video/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun URLSigningKeysApi.deleteUrlSigningKey(
    SIGNINGKEYID: String
) {
    this.deleteUrlSigningKey(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** DELETE /video/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun URLSigningKeysApi.deleteUrlSigningKeyWithResponse(
    SIGNINGKEYID: String
): Response {
    return this.deleteUrlSigningKeyWithResponse(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}
