package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface IncidentsApi {
    /** GET /data/v1/incidents */
    suspend fun listIncidents(
        limit: Int?,
        page: Int?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ): ListIncidentsResponse

    /** GET /data/v1/incidents */
    suspend fun listIncidentsWithResponse(
        limit: Int?,
        page: Int?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ): Pair<ListIncidentsResponse, Response>

    /** GET /data/v1/incidents/{INCIDENT_ID} */
    suspend fun getIncident(
        INCIDENTID: String,
        options: RequestOptions
    ): IncidentResponse

    /** GET /data/v1/incidents/{INCIDENT_ID} */
    suspend fun getIncidentWithResponse(
        INCIDENTID: String,
        options: RequestOptions
    ): Pair<IncidentResponse, Response>

    /** GET /data/v1/incidents/{INCIDENT_ID}/related */
    suspend fun listRelatedIncidents(
        INCIDENTID: String,
        limit: Int?,
        page: Int?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ): ListRelatedIncidentsResponse

    /** GET /data/v1/incidents/{INCIDENT_ID}/related */
    suspend fun listRelatedIncidentsWithResponse(
        INCIDENTID: String,
        limit: Int?,
        page: Int?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<ListRelatedIncidentsResponse, Response>
}
