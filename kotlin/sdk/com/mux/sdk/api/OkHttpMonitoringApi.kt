package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpMonitoringApi(
    public val client: APIClient,
) : MonitoringApi {
    /** GET /data/v1/monitoring/dimensions */
    public override suspend fun listMonitoringDimensions(
        options: RequestOptions
    ): ListMonitoringDimensionsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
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
        return client.execute(builder.build(), ListMonitoringDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/dimensions */
    public override suspend fun listMonitoringDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListMonitoringDimensionsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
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
        return client.executeWithResponse(builder.build(), ListMonitoringDimensionsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics */
    public override suspend fun listMonitoringMetrics(
        options: RequestOptions
    ): ListMonitoringMetricsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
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
        return client.execute(builder.build(), ListMonitoringMetricsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics */
    public override suspend fun listMonitoringMetricsWithResponse(
        options: RequestOptions
    ): Pair<ListMonitoringMetricsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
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
        return client.executeWithResponse(builder.build(), ListMonitoringMetricsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
    public override suspend fun getMonitoringBreakdown(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): GetMonitoringBreakdownResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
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
        return client.execute(builder.build(), GetMonitoringBreakdownResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
    public override suspend fun getMonitoringBreakdownWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetMonitoringBreakdownResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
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
        return client.executeWithResponse(builder.build(), GetMonitoringBreakdownResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
    public override suspend fun getMonitoringBreakdownTimeseries(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        limit: Int?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ): GetMonitoringBreakdownTimeseriesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
        urlBuilder.addPathSegment("breakdown-timeseries")
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.execute(builder.build(), GetMonitoringBreakdownTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
    public override suspend fun getMonitoringBreakdownTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        limit: Int?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetMonitoringBreakdownTimeseriesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
        urlBuilder.addPathSegment("breakdown-timeseries")
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.executeWithResponse(builder.build(), GetMonitoringBreakdownTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    public override suspend fun getMonitoringHistogramTimeseries(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): GetMonitoringHistogramTimeseriesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGHISTOGRAMMETRICID.toString())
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
        return client.execute(builder.build(), GetMonitoringHistogramTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    public override suspend fun getMonitoringHistogramTimeseriesWithResponse(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): Pair<GetMonitoringHistogramTimeseriesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGHISTOGRAMMETRICID.toString())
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
        return client.executeWithResponse(builder.build(), GetMonitoringHistogramTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
    public override suspend fun getMonitoringTimeseries(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): GetMonitoringTimeseriesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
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
        return client.execute(builder.build(), GetMonitoringTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
    public override suspend fun getMonitoringTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): Pair<GetMonitoringTimeseriesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("monitoring")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(MONITORINGMETRICID.toString())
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
        return client.executeWithResponse(builder.build(), GetMonitoringTimeseriesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
