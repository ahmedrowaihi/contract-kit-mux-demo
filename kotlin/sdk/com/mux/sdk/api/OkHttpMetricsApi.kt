package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpMetricsApi(
    public val client: APIClient,
) : MetricsApi {
    /** GET /data/v1/metrics/{METRIC_ID}/breakdown */
    public override suspend fun listBreakdownValues(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        limit: Int?,
        page: Int?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListBreakdownValuesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("breakdown")
        URLEncoding.addScalar(urlBuilder, "group_by", groupBy)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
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
        return client.execute(builder.build(), ListBreakdownValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/breakdown */
    public override suspend fun listBreakdownValuesWithResponse(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        limit: Int?,
        page: Int?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListBreakdownValuesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("breakdown")
        URLEncoding.addScalar(urlBuilder, "group_by", groupBy)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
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
        return client.executeWithResponse(builder.build(), ListBreakdownValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/overall */
    public override suspend fun getOverallValues(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ): GetOverallValuesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("overall")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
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
        return client.execute(builder.build(), GetOverallValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/overall */
    public override suspend fun getOverallValuesWithResponse(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ): Pair<GetOverallValuesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("overall")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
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
        return client.executeWithResponse(builder.build(), GetOverallValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/insights */
    public override suspend fun listInsights(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        options: RequestOptions
    ): ListInsightsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("insights")
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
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
        return client.execute(builder.build(), ListInsightsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/insights */
    public override suspend fun listInsightsWithResponse(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        options: RequestOptions
    ): Pair<ListInsightsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("insights")
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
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
        return client.executeWithResponse(builder.build(), ListInsightsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/timeseries */
    public override suspend fun getMetricTimeseriesData(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ): GetMetricTimeseriesDataResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("timeseries")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addScalar(urlBuilder, "group_by", groupBy)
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
        return client.execute(builder.build(), GetMetricTimeseriesDataResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/{METRIC_ID}/timeseries */
    public override suspend fun getMetricTimeseriesDataWithResponse(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ): Pair<GetMetricTimeseriesDataResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment(METRICID.toString())
        urlBuilder.addPathSegment("timeseries")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "measurement", measurement)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addScalar(urlBuilder, "group_by", groupBy)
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
        return client.executeWithResponse(builder.build(), GetMetricTimeseriesDataResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/comparison */
    public override suspend fun listAllMetricValues(
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ): ListAllMetricValuesResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment("comparison")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addScalar(urlBuilder, "value", value)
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
        return client.execute(builder.build(), ListAllMetricValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/metrics/comparison */
    public override suspend fun listAllMetricValuesWithResponse(
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ): Pair<ListAllMetricValuesResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("metrics")
        urlBuilder.addPathSegment("comparison")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "filters[]", filters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addArray(urlBuilder, "metric_filters[]", metricFilters], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "dimension", dimension)
        URLEncoding.addScalar(urlBuilder, "value", value)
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
        return client.executeWithResponse(builder.build(), ListAllMetricValuesResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
