package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.ByteArraySerializer
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpStreamingApi(
    public val client: APIClient,
) : StreamingApi {
    /** GET /{PLAYBACK_ID}.m3u8 */
    public override suspend fun getHlsManifest(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Boolean?,
        rokuTrickPlay: Boolean?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Boolean?,
        options: RequestOptions
    ): String {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("$PLAYBACKID.m3u8")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "redundant_streams", redundantStreams)
        URLEncoding.addScalar(urlBuilder, "roku_trick_play", rokuTrickPlay)
        URLEncoding.addScalar(urlBuilder, "default_subtitles_lang", defaultSubtitlesLang)
        URLEncoding.addScalar(urlBuilder, "max_resolution", maxResolution)
        URLEncoding.addScalar(urlBuilder, "min_resolution", minResolution)
        URLEncoding.addScalar(urlBuilder, "rendition_order", renditionOrder)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        URLEncoding.addScalar(urlBuilder, "exclude_pdt", excludePdt)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}.m3u8 */
    public override suspend fun getHlsManifestWithResponse(
        PLAYBACKID: String,
        TOKEN: String?,
        redundantStreams: Boolean?,
        rokuTrickPlay: Boolean?,
        defaultSubtitlesLang: String?,
        maxResolution: GetHlsManifest_Param_MaxResolution?,
        minResolution: GetHlsManifest_Param_MinResolution?,
        renditionOrder: GetHlsManifest_Param_RenditionOrder?,
        programStartTime: Int?,
        programEndTime: Int?,
        assetStartTime: Float?,
        assetEndTime: Float?,
        excludePdt: Boolean?,
        options: RequestOptions
    ): Pair<String, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("$PLAYBACKID.m3u8")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        URLEncoding.addScalar(urlBuilder, "redundant_streams", redundantStreams)
        URLEncoding.addScalar(urlBuilder, "roku_trick_play", rokuTrickPlay)
        URLEncoding.addScalar(urlBuilder, "default_subtitles_lang", defaultSubtitlesLang)
        URLEncoding.addScalar(urlBuilder, "max_resolution", maxResolution)
        URLEncoding.addScalar(urlBuilder, "min_resolution", minResolution)
        URLEncoding.addScalar(urlBuilder, "rendition_order", renditionOrder)
        URLEncoding.addScalar(urlBuilder, "program_start_time", programStartTime)
        URLEncoding.addScalar(urlBuilder, "program_end_time", programEndTime)
        URLEncoding.addScalar(urlBuilder, "asset_start_time", assetStartTime)
        URLEncoding.addScalar(urlBuilder, "asset_end_time", assetEndTime)
        URLEncoding.addScalar(urlBuilder, "exclude_pdt", excludePdt)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/{FILENAME} */
    public override suspend fun getStaticRendition(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ): ByteArray {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment(FILENAME.toString())
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/{FILENAME} */
    public override suspend fun getStaticRenditionWithResponse(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<ByteArray, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment(FILENAME.toString())
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), ByteArraySerializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
