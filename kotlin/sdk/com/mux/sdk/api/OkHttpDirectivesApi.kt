package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpDirectivesApi(
    public val client: APIClient,
) : DirectivesApi {
    /** GET /robots/v0/directives */
    public override suspend fun listDirectives(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): DirectiveListResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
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
        return client.execute(builder.build(), DirectiveListResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives */
    public override suspend fun listDirectivesWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<DirectiveListResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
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
        return client.executeWithResponse(builder.build(), DirectiveListResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/directives */
    public override suspend fun createDirective(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ): DirectiveResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateDirectiveRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), DirectiveResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/directives */
    public override suspend fun createDirectiveWithResponse(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ): Pair<DirectiveResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(CreateDirectiveRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), DirectiveResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID} */
    public override suspend fun getDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    ): DirectiveResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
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
        return client.execute(builder.build(), DirectiveResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID} */
    public override suspend fun getDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ): Pair<DirectiveResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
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
        return client.executeWithResponse(builder.build(), DirectiveResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
    public override suspend fun deleteDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        client.executeUnit(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
    public override suspend fun deleteDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("DELETE", null)
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeUnitWithResponse(builder.build(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
    public override suspend fun listDirectiveRuns(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): DirectiveRunListResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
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
        return client.execute(builder.build(), DirectiveRunListResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
    public override suspend fun listDirectiveRunsWithResponse(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<DirectiveRunListResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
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
        return client.executeWithResponse(builder.build(), DirectiveRunListResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
    public override suspend fun runDirective(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ): DirectiveRunResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(RunDirectiveRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), DirectiveRunResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
    public override suspend fun runDirectiveWithResponse(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ): Pair<DirectiveRunResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(RunDirectiveRequest.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), DirectiveRunResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
    public override suspend fun getDirectiveRun(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ): DirectiveRunDetailResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
        urlBuilder.addPathSegment(RUNID)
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
        return client.execute(builder.build(), DirectiveRunDetailResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
    public override suspend fun getDirectiveRunWithResponse(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ): Pair<DirectiveRunDetailResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("robots")
        urlBuilder.addPathSegment("v0")
        urlBuilder.addPathSegment("directives")
        urlBuilder.addPathSegment(DIRECTIVEID)
        urlBuilder.addPathSegment("runs")
        urlBuilder.addPathSegment(RUNID)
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
        return client.executeWithResponse(builder.build(), DirectiveRunDetailResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
