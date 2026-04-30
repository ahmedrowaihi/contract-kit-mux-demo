package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpRealTimeApi(
    public val client: APIClient,
) : RealTimeApi {
    /** GET /data/v1/realtime/dimensions */
    public override suspend fun listRealtimeDimensions(
        options: RequestOptions
    ): ListRealTimeDimensionsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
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
        return client.execute(builder.build(), ListRealTimeDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/dimensions */
    public override suspend fun listRealtimeDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListRealTimeDimensionsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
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
        return client.executeWithResponse(builder.build(), ListRealTimeDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics */
    public override suspend fun listRealtimeMetrics(
        options: RequestOptions
    ): ListRealTimeMetricsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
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
        return client.execute(builder.build(), ListRealTimeMetricsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics */
    public override suspend fun listRealtimeMetricsWithResponse(
        options: RequestOptions
    ): Pair<ListRealTimeMetricsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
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
        return client.executeWithResponse(builder.build(), ListRealTimeMetricsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
    public override suspend fun getRealtimeBreakdown(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): GetRealTimeBreakdownResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEMETRICID.toString())
        urlBuilder.addPathSegment("breakdown")
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addScalar(urlBuilder, "timestamp", timestamp)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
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
        return client.execute(builder.build(), GetRealTimeBreakdownResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
    public override suspend fun getRealtimeBreakdownWithResponse(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetRealTimeBreakdownResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEMETRICID.toString())
        urlBuilder.addPathSegment("breakdown")
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addScalar(urlBuilder, "timestamp", timestamp)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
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
        return client.executeWithResponse(builder.build(), GetRealTimeBreakdownResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    public override suspend fun getRealtimeHistogramTimeseries(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): GetRealTimeHistogramTimeseriesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEHISTOGRAMMETRICID.toString())
        urlBuilder.addPathSegment("histogram-timeseries")
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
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
        return client.execute(builder.build(), GetRealTimeHistogramTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    public override suspend fun getRealtimeHistogramTimeseriesWithResponse(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): Pair<GetRealTimeHistogramTimeseriesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEHISTOGRAMMETRICID.toString())
        urlBuilder.addPathSegment("histogram-timeseries")
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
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
        return client.executeWithResponse(builder.build(), GetRealTimeHistogramTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
    public override suspend fun getRealtimeTimeseries(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): GetRealTimeTimeseriesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEMETRICID.toString())
        urlBuilder.addPathSegment("timeseries")
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "timestamp", timestamp)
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
        return client.execute(builder.build(), GetRealTimeTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
    public override suspend fun getRealtimeTimeseriesWithResponse(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): Pair<GetRealTimeTimeseriesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("realtime")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(REALTIMEMETRICID.toString())
        urlBuilder.addPathSegment("timeseries")
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "timestamp", timestamp)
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
        return client.executeWithResponse(builder.build(), GetRealTimeTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
