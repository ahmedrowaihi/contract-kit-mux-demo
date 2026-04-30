package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/uploads */
public suspend fun DirectUploadsApi.listDirectUploads(
    limit: Int?,
    page: Int?
): ListUploadsResponse {
    return this.listDirectUploads(limit = limit, page = page, options = RequestOptions())
}

/** GET /video/v1/uploads */
public suspend fun DirectUploadsApi.listDirectUploadsWithResponse(
    limit: Int?,
    page: Int?
): Pair<ListUploadsResponse, Response> {
    return this.listDirectUploadsWithResponse(limit = limit, page = page, options = RequestOptions())
}

/** POST /video/v1/uploads */
public suspend fun DirectUploadsApi.createDirectUpload(
    body: CreateUploadRequest
): UploadResponse {
    return this.createDirectUpload(body = body, options = RequestOptions())
}

/** POST /video/v1/uploads */
public suspend fun DirectUploadsApi.createDirectUploadWithResponse(
    body: CreateUploadRequest
): Pair<UploadResponse, Response> {
    return this.createDirectUploadWithResponse(body = body, options = RequestOptions())
}

/** GET /video/v1/uploads/{UPLOAD_ID} */
public suspend fun DirectUploadsApi.getDirectUpload(
    UPLOADID: String
): UploadResponse {
    return this.getDirectUpload(UPLOADID = UPLOADID, options = RequestOptions())
}

/** GET /video/v1/uploads/{UPLOAD_ID} */
public suspend fun DirectUploadsApi.getDirectUploadWithResponse(
    UPLOADID: String
): Pair<UploadResponse, Response> {
    return this.getDirectUploadWithResponse(UPLOADID = UPLOADID, options = RequestOptions())
}

/** PUT /video/v1/uploads/{UPLOAD_ID}/cancel */
public suspend fun DirectUploadsApi.cancelDirectUpload(
    UPLOADID: String
): UploadResponse {
    return this.cancelDirectUpload(UPLOADID = UPLOADID, options = RequestOptions())
}

/** PUT /video/v1/uploads/{UPLOAD_ID}/cancel */
public suspend fun DirectUploadsApi.cancelDirectUploadWithResponse(
    UPLOADID: String
): Pair<UploadResponse, Response> {
    return this.cancelDirectUploadWithResponse(UPLOADID = UPLOADID, options = RequestOptions())
}
