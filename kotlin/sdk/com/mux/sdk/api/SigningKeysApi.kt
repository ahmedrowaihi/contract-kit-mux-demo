package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface SigningKeysApi {
    /** GET /system/v1/signing-keys */
    suspend fun listSigningKeys(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListSigningKeysResponse

    /** GET /system/v1/signing-keys */
    suspend fun listSigningKeysWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListSigningKeysResponse, Response>

    /** POST /system/v1/signing-keys */
    suspend fun createSigningKey(
        options: RequestOptions
    ): SigningKeyResponse

    /** POST /system/v1/signing-keys */
    suspend fun createSigningKeyWithResponse(
        options: RequestOptions
    ): Pair<SigningKeyResponse, Response>

    /** GET /system/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun getSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): SigningKeyResponse

    /** GET /system/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun getSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): Pair<SigningKeyResponse, Response>

    /** DELETE /system/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun deleteSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    )

    /** DELETE /system/v1/signing-keys/{SIGNING_KEY_ID} */
    suspend fun deleteSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ): Response
}
