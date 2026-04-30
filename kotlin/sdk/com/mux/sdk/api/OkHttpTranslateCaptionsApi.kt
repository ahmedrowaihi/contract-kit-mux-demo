package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpTranslateCaptionsApi(
    public val client: APIClient,
) : TranslateCaptionsApi {
    /** POST /robots/v0/jobs/translate-captions */
    public override suspend fun createTranslateCaptionsJob(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ): TranslateCaptionsJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-captions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTranslateCaptionsJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), TranslateCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/jobs/translate-captions */
    public override suspend fun createTranslateCaptionsJobWithResponse(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ): Pair<TranslateCaptionsJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-captions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateTranslateCaptionsJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), TranslateCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
    public override suspend fun getTranslateCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ): TranslateCaptionsJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-captions")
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
        return client.execute(builder.build(), TranslateCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
    public override suspend fun getTranslateCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<TranslateCaptionsJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("translate-captions")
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
        return client.executeWithResponse(builder.build(), TranslateCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
