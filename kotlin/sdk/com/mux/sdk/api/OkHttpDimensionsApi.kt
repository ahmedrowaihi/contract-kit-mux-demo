package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpDimensionsApi(
    public val client: APIClient,
) : DimensionsApi {
    /** GET /data/v1/dimensions */
    public override suspend fun listDimensions(
        options: RequestOptions
    ): ListDimensionsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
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
        return client.execute(builder.build(), ListDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/dimensions */
    public override suspend fun listDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListDimensionsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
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
        return client.executeWithResponse(builder.build(), ListDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/dimensions/{DIMENSION_ID} */
    public override suspend fun listDimensionValues(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListDimensionValuesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
        urlBuilder.addPathSegment(DIMENSIONID)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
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
        return client.execute(builder.build(), ListDimensionValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/dimensions/{DIMENSION_ID} */
    public override suspend fun listDimensionValuesWithResponse(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListDimensionValuesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
        urlBuilder.addPathSegment(DIMENSIONID)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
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
        return client.executeWithResponse(builder.build(), ListDimensionValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
    public override suspend fun listDimensionElements(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ): ListDimensionValuesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
        urlBuilder.addPathSegment(DIMENSIONID)
        urlBuilder.addPathSegment("elements")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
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
        return client.execute(builder.build(), ListDimensionValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/dimensions/{DIMENSION_ID}/elements */
    public override suspend fun listDimensionElementsWithResponse(
        DIMENSIONID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<ListDimensionValuesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("dimensions")
        urlBuilder.addPathSegment(DIMENSIONID)
        urlBuilder.addPathSegment("elements")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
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
        return client.executeWithResponse(builder.build(), ListDimensionValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
