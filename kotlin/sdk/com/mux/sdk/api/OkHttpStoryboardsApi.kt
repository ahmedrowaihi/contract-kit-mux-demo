package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.ByteArraySerializer
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpStoryboardsApi(
    public val client: APIClient,
) : StoryboardsApi {
    /** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
    public override suspend fun getImageStoryboard(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): ByteArray {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/storyboard.{EXTENSION} */
    public override suspend fun getImageStoryboardWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): Pair<ByteArray, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.$EXTENSION")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/storyboard.vtt */
    public override suspend fun getVttStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): String {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.vtt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/storyboard.vtt */
    public override suspend fun getVttStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        options: RequestOptions
    ): Pair<String, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.vtt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/storyboard.json */
    public override suspend fun getJsonStoryboard(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ): String {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.json")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        URLEncoding.addScalar(urlBuilder, "format", format)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/storyboard.json */
    public override suspend fun getJsonStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        format: GetJsonStoryboard_Param_Format?,
        options: RequestOptions
    ): Pair<String, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("storyboard.json")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        URLEncoding.addScalar(urlBuilder, "format", format)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
