package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpPlaybackRestrictionsApi(
    public val client: APIClient,
) : PlaybackRestrictionsApi {
    /** GET /video/v1/playback-restrictions */
    public override suspend fun listPlaybackRestrictions(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): ListPlaybackRestrictionsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.execute(builder.build(), ListPlaybackRestrictionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/playback-restrictions */
    public override suspend fun listPlaybackRestrictionsWithResponse(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): Pair<ListPlaybackRestrictionsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.executeWithResponse(builder.build(), ListPlaybackRestrictionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/playback-restrictions */
    public override suspend fun createPlaybackRestriction(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreatePlaybackRestrictionRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /video/v1/playback-restrictions */
    public override suspend fun createPlaybackRestrictionWithResponse(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreatePlaybackRestrictionRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    public override suspend fun getPlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): PlaybackRestrictionResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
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
        return client.execute(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    public override suspend fun getPlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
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
        return client.executeWithResponse(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    public override suspend fun deletePlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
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

    /** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    public override suspend fun deletePlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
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

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
    public override suspend fun updateReferrerDomainRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
        urlBuilder.addPathSegment("referrer")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateReferrerDomainRestrictionRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
    public override suspend fun updateReferrerDomainRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
        urlBuilder.addPathSegment("referrer")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateReferrerDomainRestrictionRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
    public override suspend fun updateUserAgentRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
        urlBuilder.addPathSegment("user_agent")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateUserAgentRestrictionRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
    public override suspend fun updateUserAgentRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("playback-restrictions")
        urlBuilder.addPathSegment(PLAYBACKRESTRICTIONID)
        urlBuilder.addPathSegment("user_agent")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PUT", null)
        val payload = client.json.encodeToString(UpdateUserAgentRestrictionRequest.serializer(), body)
        builder.method("PUT", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), PlaybackRestrictionResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
