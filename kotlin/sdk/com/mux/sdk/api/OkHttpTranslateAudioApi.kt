package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpTranslateAudioApi(
    public val client: APIClient,
) : TranslateAudioApi {
    /** POST /robots/v0/jobs/translate-audio */
    public override suspend fun createTranslateAudioJob(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ): TranslateAudioJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-audio")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTranslateAudioJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), TranslateAudioJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/jobs/translate-audio */
    public override suspend fun createTranslateAudioJobWithResponse(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ): Pair<TranslateAudioJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-audio")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTranslateAudioJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), TranslateAudioJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
    public override suspend fun getTranslateAudioJob(
        JOBID: String,
        options: RequestOptions
    ): TranslateAudioJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-audio")
        urlBuilder.addPathSegment(JOBID)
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
        return client.execute(builder.build(), TranslateAudioJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
    public override suspend fun getTranslateAudioJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<TranslateAudioJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-audio")
        urlBuilder.addPathSegment(JOBID)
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
        return client.executeWithResponse(builder.build(), TranslateAudioJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
