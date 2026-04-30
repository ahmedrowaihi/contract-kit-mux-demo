package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.ByteArraySerializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpAnimatedImagesApi(
    public val client: APIClient,
) : AnimatedImagesApi {
    /** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
    public override suspend fun getAnimated(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ): ByteArray {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("animated.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "start", start)
        URLEncoding.addScalar(urlBuilder, "end", end)
        URLEncoding.addScalar(urlBuilder, "width", width)
        URLEncoding.addScalar(urlBuilder, "height", height)
        URLEncoding.addScalar(urlBuilder, "fps", fps)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/animated.{EXTENSION} */
    public override suspend fun getAnimatedWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String?,
        start: Float?,
        end: Float?,
        width: Int?,
        height: Int?,
        fps: Int?,
        options: RequestOptions
    ): Pair<ByteArray, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("animated.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "start", start)
        URLEncoding.addScalar(urlBuilder, "end", end)
        URLEncoding.addScalar(urlBuilder, "width", width)
        URLEncoding.addScalar(urlBuilder, "height", height)
        URLEncoding.addScalar(urlBuilder, "fps", fps)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
