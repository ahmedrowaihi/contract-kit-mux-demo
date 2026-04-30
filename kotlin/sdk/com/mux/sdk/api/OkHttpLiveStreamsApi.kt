package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpLiveStreamsApi(
    public val client: APIClient,
) : LiveStreamsApi {
    /** GET /video/v1/live-streams */
    public override suspend fun listLiveStreams(
        limit: Int?,
        page: Int?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ): ListLiveStreamsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "stream_key", streamKey)
        URLEncoding.addScalar(urlBuilder, "status", status)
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
        return client.execute(builder.build(), ListLiveStreamsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams */
    public override suspend fun listLiveStreamsWithResponse(
        limit: Int?,
        page: Int?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ): Pair<ListLiveStreamsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "stream_key", streamKey)
        URLEncoding.addScalar(urlBuilder, "status", status)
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
        return client.executeWithResponse(builder.build(), ListLiveStreamsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams */
    public override suspend fun createLiveStream(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateLiveStreamRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams */
    public override suspend fun createLiveStreamWithResponse(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateLiveStreamRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun getLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun getLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun deleteLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun deleteLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun updateLiveStream(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateLiveStreamRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
    public override suspend fun updateLiveStreamWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(UpdateLiveStreamRequest.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
    public override suspend fun createLiveStreamPlaybackId(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): CreatePlaybackIDResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
    public override suspend fun createLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): Pair<CreatePlaybackIDResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): GetLiveStreamPlaybackIDResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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
        return client.execute(builder.build(), GetLiveStreamPlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetLiveStreamPlaybackIDResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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
        return client.executeWithResponse(builder.build(), GetLiveStreamPlaybackIDResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun deleteLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    public override suspend fun deleteLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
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

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
    public override suspend fun resetStreamKey(
        LIVESTREAMID: String,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("reset-stream-key")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
    public override suspend fun resetStreamKeyWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("reset-stream-key")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
    public override suspend fun signalLiveStreamComplete(
        LIVESTREAMID: String,
        options: RequestOptions
    ): SignalLiveStreamCompleteResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("complete")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), SignalLiveStreamCompleteResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
    public override suspend fun signalLiveStreamCompleteWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<SignalLiveStreamCompleteResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("complete")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), SignalLiveStreamCompleteResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
    public override suspend fun disableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): DisableLiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("disable")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), DisableLiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
    public override suspend fun disableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<DisableLiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("disable")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), DisableLiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
    public override suspend fun enableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): EnableLiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("enable")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), EnableLiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
    public override suspend fun enableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<EnableLiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("enable")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), EnableLiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
    public override suspend fun updateLiveStreamEmbeddedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("embedded-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamEmbeddedSubtitlesRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
    public override suspend fun updateLiveStreamEmbeddedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("embedded-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamEmbeddedSubtitlesRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
    public override suspend fun updateLiveStreamGeneratedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("generated-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamGeneratedSubtitlesRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
    public override suspend fun updateLiveStreamGeneratedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("generated-subtitles")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamGeneratedSubtitlesRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
    public override suspend fun createLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ): SimulcastTargetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateSimulcastTargetRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), SimulcastTargetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
    public override suspend fun createLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ): Pair<SimulcastTargetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateSimulcastTargetRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), SimulcastTargetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    public override suspend fun getLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): SimulcastTargetResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        urlBuilder.addPathSegment(SIMULCASTTARGETID)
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
        return client.execute(builder.build(), SimulcastTargetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    public override suspend fun getLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): Pair<SimulcastTargetResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        urlBuilder.addPathSegment(SIMULCASTTARGETID)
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
        return client.executeWithResponse(builder.build(), SimulcastTargetResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    public override suspend fun deleteLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        urlBuilder.addPathSegment(SIMULCASTTARGETID)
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

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    public override suspend fun deleteLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("simulcast-targets")
        urlBuilder.addPathSegment(SIMULCASTTARGETID)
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

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    public override suspend fun updateLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ): LiveStreamResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("new-asset-settings")
        urlBuilder.addPathSegment("static-renditions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    public override suspend fun updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("new-asset-settings")
        urlBuilder.addPathSegment("static-renditions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), LiveStreamResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    public override suspend fun deleteLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("new-asset-settings")
        urlBuilder.addPathSegment("static-renditions")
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

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    public override suspend fun deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("live-streams")
        urlBuilder.addPathSegment(LIVESTREAMID)
        urlBuilder.addPathSegment("new-asset-settings")
        urlBuilder.addPathSegment("static-renditions")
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
