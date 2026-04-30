package com.mux.sdk.api

import com.mux.sdk.models.*
import kotlinx.serialization.builtins.serializer
import okhttp3.Request
import okhttp3.Response

public class OkHttpIncidentsApi(
    public val client: APIClient,
) : IncidentsApi {
    /** GET /data/v1/incidents */
    public override suspend fun listIncidents(
        limit: Int?,
        page: Int?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ): ListIncidentsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addScalar(urlBuilder, "status", status)
        URLEncoding.addScalar(urlBuilder, "severity", severity)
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
        return client.execute(builder.build(), ListIncidentsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/incidents */
    public override suspend fun listIncidentsWithResponse(
        limit: Int?,
        page: Int?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ): Pair<ListIncidentsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
        URLEncoding.addScalar(urlBuilder, "order_by", orderBy)
        URLEncoding.addScalar(urlBuilder, "order_direction", orderDirection)
        URLEncoding.addScalar(urlBuilder, "status", status)
        URLEncoding.addScalar(urlBuilder, "severity", severity)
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
        return client.executeWithResponse(builder.build(), ListIncidentsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/incidents/{INCIDENT_ID} */
    public override suspend fun getIncident(
        INCIDENTID: String,
        options: RequestOptions
    ): IncidentResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        urlBuilder.addPathSegment(INCIDENTID)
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
        return client.execute(builder.build(), IncidentResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/incidents/{INCIDENT_ID} */
    public override suspend fun getIncidentWithResponse(
        INCIDENTID: String,
        options: RequestOptions
    ): Pair<IncidentResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        urlBuilder.addPathSegment(INCIDENTID)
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
        return client.executeWithResponse(builder.build(), IncidentResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/incidents/{INCIDENT_ID}/related */
    public override suspend fun listRelatedIncidents(
        INCIDENTID: String,
        limit: Int?,
        page: Int?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ): ListRelatedIncidentsResponse {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        urlBuilder.addPathSegment(INCIDENTID)
        urlBuilder.addPathSegment("related")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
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
        return client.execute(builder.build(), ListRelatedIncidentsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }

    /** GET /data/v1/incidents/{INCIDENT_ID}/related */
    public override suspend fun listRelatedIncidentsWithResponse(
        INCIDENTID: String,
        limit: Int?,
        page: Int?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<ListRelatedIncidentsResponse, Response> {
        val client = options.client ?: this.client
        val baseUrl = options.baseUrl ?: client.baseUrl
        var urlBuilder = baseUrl.newBuilder()
        urlBuilder.addPathSegment("data")
        urlBuilder.addPathSegment("v1")
        urlBuilder.addPathSegment("incidents")
        urlBuilder.addPathSegment(INCIDENTID)
        urlBuilder.addPathSegment("related")
        URLEncoding.addScalar(urlBuilder, "limit", limit)
        URLEncoding.addScalar(urlBuilder, "page", page)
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
        return client.executeWithResponse(builder.build(), ListRelatedIncidentsResponse.serializer(), timeout = options.timeout, extraInterceptors = options.requestInterceptors, responseValidator = options.responseValidator, responseTransformer = options.responseTransformer)
    }
}
