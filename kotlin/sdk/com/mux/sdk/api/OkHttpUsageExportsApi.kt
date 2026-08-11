package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpUsageExportsApi(
    public val client: APIClient,
) : UsageExportsApi {
    /** GET /system/v1/usage/exports */
    public override suspend fun listUsageExports(
        limit: Int?,
        page: Int?,
        timeframe]: List<String>?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ): ListUsageExportsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("system")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("usage")
        urlBuilder.addPathSegment("exports")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "download_url_ttl", downloadUrlTtl)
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
        return client.execute(builder.build(), ListUsageExportsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /system/v1/usage/exports */
    public override suspend fun listUsageExportsWithResponse(
        limit: Int?,
        page: Int?,
        timeframe]: List<String>?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ): Pair<ListUsageExportsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("system")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("usage")
        urlBuilder.addPathSegment("exports")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addArray(urlBuilder, "timeframe[]", timeframe], style = QueryStyle.FORM, explode = true)
        URLEncoding.addScalar(urlBuilder, "download_url_ttl", downloadUrlTtl)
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
        return client.executeWithResponse(builder.build(), ListUsageExportsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
