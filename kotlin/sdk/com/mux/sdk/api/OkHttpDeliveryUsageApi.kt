package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpDeliveryUsageApi(
    public val client: APIClient,
) : DeliveryUsageApi {
    /** GET /video/v1/delivery-usage */
    public override suspend fun listDeliveryUsage(
        page: Int?,
        limit: Int?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListDeliveryUsageResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("delivery-usage")
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "asset_id", assetId)
        URLEncoding.addScalar(urlBuilder, "live_stream_id", liveStreamId)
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
        return client.execute(builder.build(), ListDeliveryUsageResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /video/v1/delivery-usage */
    public override suspend fun listDeliveryUsageWithResponse(
        page: Int?,
        limit: Int?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListDeliveryUsageResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("video")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("delivery-usage")
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "asset_id", assetId)
        URLEncoding.addScalar(urlBuilder, "live_stream_id", liveStreamId)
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
        return client.executeWithResponse(builder.build(), ListDeliveryUsageResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
