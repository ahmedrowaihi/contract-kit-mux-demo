package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface URLSigningKeysApi {
    /** GET /video/v1/signing-keys */
    suspend fun listUrlSigningKeys(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListSigningKeysResponse

    /** GET /video/v1/signing-keys */
    suspend fun listUrlSigningKeysWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListSigningKeysResponse, Response>

    /** POST /video/v1/signing-keys */
    suspend fun createUrlSigningKey(
        options: RequestOptions
    ): SigningKeyCreateResponse

    /** POST /video/v1/signing-keys */
    suspend fun createUrlSigningKeyWithResponse(
        options: RequestOptions
    ): Pair<SigningKeyCreateResponse, Response>

    /** GET /video/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun getUrlSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): SigningKeyResponse

    /** GET /video/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun getUrlSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): Pair<SigningKeyResponse, Response>

    /** DELETE /video/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun deleteUrlSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun deleteUrlSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): Response
}
