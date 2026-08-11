package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpGeneratePremiumCaptionsApi(
    public val client: APIClient,
) : GeneratePremiumCaptionsApi {
    /** POST /robots/v0/jobs/generate-premium-captions */
    public override suspend fun createGeneratePremiumCaptionsJob(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ): GeneratePremiumCaptionsJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("generate-premium-captions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateGeneratePremiumCaptionsJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), GeneratePremiumCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/jobs/generate-premium-captions */
    public override suspend fun createGeneratePremiumCaptionsJobWithResponse(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ): Pair<GeneratePremiumCaptionsJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("generate-premium-captions")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateGeneratePremiumCaptionsJobRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), GeneratePremiumCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
    public override suspend fun getGeneratePremiumCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ): GeneratePremiumCaptionsJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("generate-premium-captions")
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
        return client.execute(builder.build(), GeneratePremiumCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
    public override suspend fun getGeneratePremiumCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<GeneratePremiumCaptionsJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment("generate-premium-captions")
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
        return client.executeWithResponse(builder.build(), GeneratePremiumCaptionsJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
