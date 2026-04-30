package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/incidents */
public suspend fun IncidentsApi.listIncidents(
    limit: Int?,
    page: Int?,
    orderBy: ListIncidents_Param_OrderBy?,
    orderDirection: ListIncidents_Param_OrderDirection?,
    status: ListIncidents_Param_Status?,
    severity: ListIncidents_Param_Severity?
): ListIncidentsResponse {
    return this.listIncidents(limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, status = status, severity = severity, options = RequestOptions())
}

/** GET /data/v1/incidents */
public suspend fun IncidentsApi.listIncidentsWithResponse(
    limit: Int?,
    page: Int?,
    orderBy: ListIncidents_Param_OrderBy?,
    orderDirection: ListIncidents_Param_OrderDirection?,
    status: ListIncidents_Param_Status?,
    severity: ListIncidents_Param_Severity?
): Pair<ListIncidentsResponse, Response> {
    return this.listIncidentsWithResponse(limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, status = status, severity = severity, options = RequestOptions())
}

/** GET /data/v1/incidents/{INCIDENT_ID} */
public suspend fun IncidentsApi.getIncident(
    INCIDENTID: String
): IncidentResponse {
    return this.getIncident(INCIDENTID = INCIDENTID, options = RequestOptions())
}

/** GET /data/v1/incidents/{INCIDENT_ID} */
public suspend fun IncidentsApi.getIncidentWithResponse(
    INCIDENTID: String
): Pair<IncidentResponse, Response> {
    return this.getIncidentWithResponse(INCIDENTID = INCIDENTID, options = RequestOptions())
}

/** GET /data/v1/incidents/{INCIDENT_ID}/related */
public suspend fun IncidentsApi.listRelatedIncidents(
    INCIDENTID: String,
    limit: Int?,
    page: Int?,
    orderBy: ListRelatedIncidents_Param_OrderBy?,
    orderDirection: ListRelatedIncidents_Param_OrderDirection?
): ListRelatedIncidentsResponse {
    return this.listRelatedIncidents(INCIDENTID = INCIDENTID, limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/incidents/{INCIDENT_ID}/related */
public suspend fun IncidentsApi.listRelatedIncidentsWithResponse(
    INCIDENTID: String,
    limit: Int?,
    page: Int?,
    orderBy: ListRelatedIncidents_Param_OrderBy?,
    orderDirection: ListRelatedIncidents_Param_OrderDirection?
): Pair<ListRelatedIncidentsResponse, Response> {
    return this.listRelatedIncidentsWithResponse(INCIDENTID = INCIDENTID, limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}
