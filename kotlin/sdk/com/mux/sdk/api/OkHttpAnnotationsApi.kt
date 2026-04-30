package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

public class OkHttpAnnotationsApi(
    public val client: APIClient,
) : AnnotationsApi {
    /** GET /data/v1/annotations */
    public override suspend fun listAnnotations(
        limit: Int?,
        page: Int?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListAnnotationsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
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
        return client.execute(builder.build(), ListAnnotationsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/annotations */
    public override suspend fun listAnnotationsWithResponse(
        limit: Int?,
        page: Int?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListAnnotationsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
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
        return client.executeWithResponse(builder.build(), ListAnnotationsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /data/v1/annotations */
    public override suspend fun createAnnotation(
        body: AnnotationInput,
        options: RequestOptions
    ): AnnotationResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(AnnotationInput.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** POST /data/v1/annotations */
    public override suspend fun createAnnotationWithResponse(
        body: AnnotationInput,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("POST", null)
        val payload = client.json.encodeToString(AnnotationInput.serializer(), body)
        builder.method("POST", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun getAnnotation(
        ANNOTATIONID: String,
        options: RequestOptions
    ): AnnotationResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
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
        return client.execute(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun getAnnotationWithResponse(
        ANNOTATIONID: String,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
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
        return client.executeWithResponse(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** DELETE /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun deleteAnnotation(
        ANNOTATIONID: String,
        options: RequestOptions
    ) {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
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

    /** DELETE /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun deleteAnnotationWithResponse(
        ANNOTATIONID: String,
        options: RequestOptions
    ): Response {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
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

    /** PATCH /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun updateAnnotation(
        ANNOTATIONID: String,
        body: AnnotationInput,
        options: RequestOptions
    ): AnnotationResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(AnnotationInput.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.execute(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** PATCH /data/v1/annotations/{ANNOTATION_ID} */
    public override suspend fun updateAnnotationWithResponse(
        ANNOTATIONID: String,
        body: AnnotationInput,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("annotations")
        urlBuilder.addPathSegment(ANNOTATIONID)
        val url = urlBuilder.build()
        val builder = Request.Builder().url(url).method("PATCH", null)
        val payload = client.json.encodeToString(AnnotationInput.serializer(), body)
        builder.method("PATCH", payload.toRequestBody("application/json".toMediaType()))
        var currentUrl = url
        for (schemeName in listOf("accessToken", "authorizationToken")) {
            client.auth[schemeName]?.let { auth -> currentUrl = auth.apply(builder, currentUrl) }
        }
        builder.url(currentUrl)
        for (header in options.headers) {
            builder.header(header.key, header.value)
        }
        return client.executeWithResponse(builder.build(), AnnotationResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
