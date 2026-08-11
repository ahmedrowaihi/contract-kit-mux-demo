package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpEngagementApi(
    public val client: APIClient,
) : EngagementApi {
    /** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
    public override suspend fun getEngagementHeatmapAsset(
        ASSETID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.execute(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
    public override suspend fun getEngagementHeatmapAssetWithResponse(
        ASSETID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.executeWithResponse(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
    public override suspend fun getEngagementHeatmapVideo(
        VIDEOID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("videos")
        urlBuilder.addPathSegment(VIDEOID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.execute(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
    public override suspend fun getEngagementHeatmapVideoWithResponse(
        VIDEOID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("videos")
        urlBuilder.addPathSegment(VIDEOID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.executeWithResponse(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
    public override suspend fun getEngagementHeatmapPlaybackId(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.execute(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
    public override suspend fun getEngagementHeatmapPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("heatmap")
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
        return client.executeWithResponse(builder.build(), GetEngagementHeatmapResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
    public override suspend fun getEngagementHotspotsAsset(
        ASSETID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.execute(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
    public override suspend fun getEngagementHotspotsAssetWithResponse(
        ASSETID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("assets")
        urlBuilder.addPathSegment(ASSETID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.executeWithResponse(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
    public override suspend fun getEngagementHotspotsVideo(
        VIDEOID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("videos")
        urlBuilder.addPathSegment(VIDEOID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.execute(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
    public override suspend fun getEngagementHotspotsVideoWithResponse(
        VIDEOID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("videos")
        urlBuilder.addPathSegment(VIDEOID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.executeWithResponse(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
    public override suspend fun getEngagementHotspotsPlaybackId(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.execute(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
    public override suspend fun getEngagementHotspotsPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("engagement")
        urlBuilder.addPathSegment("playback-ids")
        urlBuilder.addPathSegment(PLAYBACKID)
        urlBuilder.addPathSegment("hotspots")
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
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
        return client.executeWithResponse(builder.build(), GetEngagementHotspotsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
