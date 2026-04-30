package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface DirectUploadsApi {
    /** GET /video/v1/uploads */
    suspend fun listDirectUploads(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListUploadsResponse

    /** GET /video/v1/uploads */
    suspend fun listDirectUploadsWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListUploadsResponse, Response>

    /** POST /video/v1/uploads */
    suspend fun createDirectUpload(
        body: CreateUploadRequest,
        options: RequestOptions
    ): UploadResponse

    /** POST /video/v1/uploads */
    suspend fun createDirectUploadWithResponse(
        body: CreateUploadRequest,
        options: RequestOptions
    ): Pair<UploadResponse, Response>

    /** GET /video/v1/uploads/{UPLOAD_ID} */
    suspend fun getDirectUpload(
        UPLOADID: String,
        options: RequestOptions
    ): UploadResponse

    /** GET /video/v1/uploads/{UPLOAD_ID} */
    suspend fun getDirectUploadWithResponse(
        UPLOADID: String,
        options: RequestOptions
    ): Pair<UploadResponse, Response>

    /** PUT /video/v1/uploads/{UPLOAD_ID}/cancel */
    suspend fun cancelDirectUpload(
        UPLOADID: String,
        options: RequestOptions
    ): UploadResponse

    /** PUT /video/v1/uploads/{UPLOAD_ID}/cancel */
    suspend fun cancelDirectUploadWithResponse(
        UPLOADID: String,
        options: RequestOptions
    ): Pair<UploadResponse, Response>
}
