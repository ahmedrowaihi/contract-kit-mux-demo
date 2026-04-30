package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /system/v1/signing-keys */
public suspend fun SigningKeysApi.listSigningKeys(
    limit: Int?,
    page: Int?
): ListSigningKeysResponse {
    return this.listSigningKeys(limit = limit, page = page, options = RequestOptions())
}

/** GET /system/v1/signing-keys */
public suspend fun SigningKeysApi.listSigningKeysWithResponse(
    limit: Int?,
    page: Int?
): Pair<ListSigningKeysResponse, Response> {
    return this.listSigningKeysWithResponse(limit = limit, page = page, options = RequestOptions())
}

/** POST /system/v1/signing-keys */
public suspend fun SigningKeysApi.createSigningKey(): SigningKeyResponse {
    return this.createSigningKey(options = RequestOptions())
}

/** POST /system/v1/signing-keys */
public suspend fun SigningKeysApi.createSigningKeyWithResponse(): Pair<SigningKeyResponse, Response> {
    return this.createSigningKeyWithResponse(options = RequestOptions())
}

/** GET /system/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun SigningKeysApi.getSigningKey(
    SIGNINGKEYID: String
): SigningKeyResponse {
    return this.getSigningKey(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** GET /system/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun SigningKeysApi.getSigningKeyWithResponse(
    SIGNINGKEYID: String
): Pair<SigningKeyResponse, Response> {
    return this.getSigningKeyWithResponse(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** DELETE /system/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun SigningKeysApi.deleteSigningKey(
    SIGNINGKEYID: String
) {
    this.deleteSigningKey(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}

/** DELETE /system/v1/signing-keys/{SIGNING_KEY_ID} */
public suspend fun SigningKeysApi.deleteSigningKeyWithResponse(
    SIGNINGKEYID: String
): Response {
    return this.deleteSigningKeyWithResponse(SIGNINGKEYID = SIGNINGKEYID, options = RequestOptions())
}
