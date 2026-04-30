package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpVideoViewsApi(
    public val client: APIClient,
) : VideoViewsApi {
    /** GET /data/v1/video-views */
    public override suspend fun listVideoViews(
        limit: Int?,
        page: Int?,
        viewerId: String?,
        errorId: Int?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListVideoViewsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("video-views")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "viewer_id", viewerId)
        URLEncoding.addScalar(urlBuilder, "error_id", errorId)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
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
        return client.execute(builder.build(), ListVideoViewsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/video-views */
    public override suspend fun listVideoViewsWithResponse(
        limit: Int?,
        page: Int?,
        viewerId: String?,
        errorId: Int?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListVideoViewsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("video-views")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "viewer_id", viewerId)
        URLEncoding.addScalar(urlBuilder, "error_id", errorId)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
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
        return client.executeWithResponse(builder.build(), ListVideoViewsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
    public override suspend fun getVideoView(
        VIDEOVIEWID: String,
        options: RequestOptions
    ): VideoViewResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("video-views")
        urlBuilder.addPathSegment(VIDEOVIEWID)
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
        return client.execute(builder.build(), VideoViewResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
    public override suspend fun getVideoViewWithResponse(
        VIDEOVIEWID: String,
        options: RequestOptions
    ): Pair<VideoViewResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("video-views")
        urlBuilder.addPathSegment(VIDEOVIEWID)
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
        return client.executeWithResponse(builder.build(), VideoViewResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
