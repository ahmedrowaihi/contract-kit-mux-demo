package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.ByteArraySerializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpThumbnailsApi(
    public val client: APIClient,
) : ThumbnailsApi {
    /** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
    public override suspend fun getThumbnail(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Boolean?,
        flipH: Boolean?,
        programTime: Int?,
        latest: Boolean?,
        options: RequestOptions
    ): ByteArray {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("thumbnail.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "time", time)
        URLEncoding.addScalar(urlBuilder, "width", width)
        URLEncoding.addScalar(urlBuilder, "height", height)
        URLEncoding.addScalar(urlBuilder, "rotate", rotate)
        URLEncoding.addScalar(urlBuilder, "fit_mode", fitMode)
        URLEncoding.addScalar(urlBuilder, "flip_v", flipV)
        URLEncoding.addScalar(urlBuilder, "flip_h", flipH)
        URLEncoding.addScalar(urlBuilder, "program_time", programTime)
        URLEncoding.addScalar(urlBuilder, "latest", latest)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/thumbnail.{EXTENSION} */
    public override suspend fun getThumbnailWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String?,
        time: Float?,
        width: Int?,
        height: Int?,
        rotate: GetThumbnail_Param_Rotate?,
        fitMode: GetThumbnail_Param_FitMode?,
        flipV: Boolean?,
        flipH: Boolean?,
        programTime: Int?,
        latest: Boolean?,
        options: RequestOptions
    ): Pair<ByteArray, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("thumbnail.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "time", time)
        URLEncoding.addScalar(urlBuilder, "width", width)
        URLEncoding.addScalar(urlBuilder, "height", height)
        URLEncoding.addScalar(urlBuilder, "rotate", rotate)
        URLEncoding.addScalar(urlBuilder, "fit_mode", fitMode)
        URLEncoding.addScalar(urlBuilder, "flip_v", flipV)
        URLEncoding.addScalar(urlBuilder, "flip_h", flipH)
        URLEncoding.addScalar(urlBuilder, "program_time", programTime)
        URLEncoding.addScalar(urlBuilder, "latest", latest)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
