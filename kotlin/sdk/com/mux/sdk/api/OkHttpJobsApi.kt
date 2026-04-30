package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpJobsApi(
    public val client: APIClient,
) : JobsApi {
    /** GET /robots/v0/jobs */
    public override suspend fun listJobs(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListJobsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        URLEncoding.addScalar(urlBuilder, "workflow", workflow)
        URLEncoding.addScalar(urlBuilder, "status", status)
        URLEncoding.addScalar(urlBuilder, "asset_id", assetId)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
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
        return client.execute(builder.build(), ListJobsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/jobs */
    public override suspend fun listJobsWithResponse(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListJobsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        URLEncoding.addScalar(urlBuilder, "workflow", workflow)
        URLEncoding.addScalar(urlBuilder, "status", status)
        URLEncoding.addScalar(urlBuilder, "asset_id", assetId)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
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
        return client.executeWithResponse(builder.build(), ListJobsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/jobs/{JOB_ID}/cancel */
    public override suspend fun cancelJob(
        JOBID: String,
        options: RequestOptions
    ): CancelJobResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment(JOBID)
        urlBuilder.addPathSegment("cancel")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), CancelJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/jobs/{JOB_ID}/cancel */
    public override suspend fun cancelJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<CancelJobResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("jobs")
        urlBuilder.addPathSegment(JOBID)
        urlBuilder.addPathSegment("cancel")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), CancelJobResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
