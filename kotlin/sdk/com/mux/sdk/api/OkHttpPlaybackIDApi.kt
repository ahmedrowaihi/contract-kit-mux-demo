package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpPlaybackIDApi(
    public val client: APIClient,
) : PlaybackIDApi {
    /** GET /video/v1/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getAssetOrLivestreamId(
        PLAYBACKID: String,
        options: RequestOptions
    ): GetAssetOrLiveStreamIdResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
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
        return client.execute(builder.build(), GetAssetOrLiveStreamIdResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/playback-ids/{PLAYBACK_ID} */
    public override suspend fun getAssetOrLivestreamIdWithResponse(
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetAssetOrLiveStreamIdResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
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
        return client.executeWithResponse(builder.build(), GetAssetOrLiveStreamIdResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
