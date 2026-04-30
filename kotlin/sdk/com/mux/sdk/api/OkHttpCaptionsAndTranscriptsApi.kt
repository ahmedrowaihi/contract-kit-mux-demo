package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpCaptionsAndTranscriptsApi(
    public val client: APIClient,
) : CaptionsAndTranscriptsApi {
    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
    public override suspend fun getVttTextTrack(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): String {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("text")
        urlBuilder.addPathSegment("$TRACKID.vtt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt */
    public override suspend fun getVttTextTrackWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<String, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("text")
        urlBuilder.addPathSegment("$TRACKID.vtt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
    public override suspend fun getTranscript(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): String {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("text")
        urlBuilder.addPathSegment("$TRACKID.txt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt */
    public override suspend fun getTranscriptWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String?,
        options: RequestOptions
    ): Pair<String, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("text")
        urlBuilder.addPathSegment("$TRACKID.txt")
        URLEncoding.addScalar(urlBuilder, "TOKEN", TOKEN)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("GET", null)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), String.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
