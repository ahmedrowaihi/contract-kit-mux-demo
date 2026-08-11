package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpAssetsApi(
    public val client: APIClient,
) : AssetsApi {
    /** GET /video/v1/assets */
    public override suspend fun listAssets(
        limit: Int?,
        page: Int?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ): ListAssetsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "cursor", cursor)
        URLEncoding.addScalar(urlBuilder, "live_stream_id", liveStreamId)
        URLEncoding.addScalar(urlBuilder, "upload_id", uploadId)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), ListAssetsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets */
    public override suspend fun listAssetsWithResponse(
        limit: Int?,
        page: Int?,
        cursor: String?,
        liveStreamId: String?,
        uploadId: String?,
        options: RequestOptions
    ): Pair<ListAssetsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "cursor", cursor)
        URLEncoding.addScalar(urlBuilder, "live_stream_id", liveStreamId)
        URLEncoding.addScalar(urlBuilder, "upload_id", uploadId)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), ListAssetsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets */
    public override suspend fun createAsset(
        body: CreateAssetRequest,
        options: RequestOptions
    ): AssetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateAssetRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets */
    public override suspend fun createAssetWithResponse(
        body: CreateAssetRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateAssetRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID} */
    public override suspend fun getAsset(
        ASSETID: String,
        options: RequestOptions
    ): AssetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID} */
    public override suspend fun getAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<AssetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/assets/{ASSET_ID} */
    public override suspend fun deleteAsset(
        ASSETID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /video/v1/assets/{ASSET_ID} */
    public override suspend fun deleteAssetWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** PATCH /video/v1/assets/{ASSET_ID} */
    public override suspend fun updateAsset(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ): AssetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateAssetRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PATCH /video/v1/assets/{ASSET_ID} */
    public override suspend fun updateAssetWithResponse(
        ASSETID: String,
        body: UpdateAssetRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateAssetRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/input-info */
    public override suspend fun getAssetInputInfo(
        ASSETID: String,
        options: RequestOptions
    ): GetAssetInputInfoResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("input-info")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GetAssetInputInfoResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/input-info */
    public override suspend fun getAssetInputInfoWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<GetAssetInputInfoResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("input-info")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GetAssetInputInfoResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/playback-ids */
    public override suspend fun createAssetPlaybackId(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): CreatePlaybackIDResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreatePlaybackIDRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), CreatePlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/playback-ids */
    public override suspend fun createAssetPlaybackIdWithResponse(
        ASSETID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): Pair<CreatePlaybackIDResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreatePlaybackIDRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), CreatePlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): GetAssetPlaybackIDResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GetAssetPlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetAssetPlaybackIDResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GetAssetPlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun deleteAssetPlaybackId(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun deleteAssetPlaybackIdWithResponse(
        ASSETID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
    public override suspend fun updateAssetMp4Support(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ): AssetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("mp4-support")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateAssetMP4SupportRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/assets/{ASSET_ID}/mp4-support */
    public override suspend fun updateAssetMp4SupportWithResponse(
        ASSETID: String,
        body: UpdateAssetMP4SupportRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("mp4-support")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateAssetMP4SupportRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/assets/{ASSET_ID}/master-access */
    public override suspend fun updateAssetMasterAccess(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ): AssetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("master-access")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateAssetMasterAccessRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/assets/{ASSET_ID}/master-access */
    public override suspend fun updateAssetMasterAccessWithResponse(
        ASSETID: String,
        body: UpdateAssetMasterAccessRequest,
        options: RequestOptions
    ): Pair<AssetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("master-access")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateAssetMasterAccessRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AssetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/static-renditions */
    public override suspend fun createAssetStaticRendition(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ): CreateStaticRenditionResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("static-renditions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateStaticRenditionRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), CreateStaticRenditionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/static-renditions */
    public override suspend fun createAssetStaticRenditionWithResponse(
        ASSETID: String,
        body: CreateStaticRenditionRequest,
        options: RequestOptions
    ): Pair<CreateStaticRenditionResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("static-renditions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateStaticRenditionRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), CreateStaticRenditionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
    public override suspend fun deleteAssetStaticRendition(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("static-renditions")
        urlBuilder.addPathSegment(STATICRENDITIONID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/static-renditions/{STATIC_RENDITION_ID} */
    public override suspend fun deleteAssetStaticRenditionWithResponse(
        ASSETID: String,
        STATICRENDITIONID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("static-renditions")
        urlBuilder.addPathSegment(STATICRENDITIONID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** POST /video/v1/assets/{ASSET_ID}/tracks */
    public override suspend fun createAssetTrack(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ): CreateTrackResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTrackRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), CreateTrackResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/tracks */
    public override suspend fun createAssetTrackWithResponse(
        ASSETID: String,
        body: CreateTrackRequest,
        options: RequestOptions
    ): Pair<CreateTrackResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTrackRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), CreateTrackResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    public override suspend fun deleteAssetTrack(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    public override suspend fun deleteAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    public override suspend fun updateAssetTrack(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ): UpdateAssetTrackResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateAssetTrackRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), UpdateAssetTrackResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PATCH /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID} */
    public override suspend fun updateAssetTrackWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: UpdateAssetTrackRequest,
        options: RequestOptions
    ): Pair<UpdateAssetTrackResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateAssetTrackRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), UpdateAssetTrackResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
    public override suspend fun generateAssetTrackSubtitles(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ): GenerateTrackSubtitlesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        urlBuilder.addPathSegment("generate-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(GenerateTrackSubtitlesRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GenerateTrackSubtitlesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/tracks/{TRACK_ID}/generate-subtitles */
    public override suspend fun generateAssetTrackSubtitlesWithResponse(
        ASSETID: String,
        TRACKID: String,
        body: GenerateTrackSubtitlesRequest,
        options: RequestOptions
    ): Pair<GenerateTrackSubtitlesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("tracks")
        urlBuilder.addPathSegment(TRACKID)
        urlBuilder.addPathSegment("generate-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(GenerateTrackSubtitlesRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GenerateTrackSubtitlesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun getAssetShots(
        ASSETID: String,
        options: RequestOptions
    ): GetAssetShotsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GetAssetShotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun getAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Pair<GetAssetShotsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GetAssetShotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun generateAssetShots(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ): GenerateAssetShotsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(GenerateAssetShotsRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GenerateAssetShotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun generateAssetShotsWithResponse(
        ASSETID: String,
        body: GenerateAssetShotsRequest,
        options: RequestOptions
    ): Pair<GenerateAssetShotsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(GenerateAssetShotsRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GenerateAssetShotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun deleteAssetShots(
        ASSETID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /video/v1/assets/{ASSET_ID}/shots */
    public override suspend fun deleteAssetShotsWithResponse(
        ASSETID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("shots")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }
}
