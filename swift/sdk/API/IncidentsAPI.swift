import Foundation

public protocol IncidentsAPI {
    /// GET /data/v1/incidents
    func listIncidents(
        limit: Int32?,
        page: Int32?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ) async throws -> ListIncidentsResponse

    /// GET /data/v1/incidents
    func listIncidentsWithResponse(
        limit: Int32?,
        page: Int32?,
        orderBy: ListIncidents_Param_OrderBy?,
        orderDirection: ListIncidents_Param_OrderDirection?,
        status: ListIncidents_Param_Status?,
        severity: ListIncidents_Param_Severity?,
        options: RequestOptions
    ) async throws -> (ListIncidentsResponse, HTTPURLResponse)

    /// GET /data/v1/incidents/{INCIDENT_ID}
    func getIncident(
        INCIDENTID: String,
        options: RequestOptions
    ) async throws -> IncidentResponse

    /// GET /data/v1/incidents/{INCIDENT_ID}
    func getIncidentWithResponse(
        INCIDENTID: String,
        options: RequestOptions
    ) async throws -> (IncidentResponse, HTTPURLResponse)

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    func listRelatedIncidents(
        INCIDENTID: String,
        limit: Int32?,
        page: Int32?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> ListRelatedIncidentsResponse

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    func listRelatedIncidentsWithResponse(
        INCIDENTID: String,
        limit: Int32?,
        page: Int32?,
        orderBy: ListRelatedIncidents_Param_OrderBy?,
        orderDirection: ListRelatedIncidents_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (ListRelatedIncidentsResponse, HTTPURLResponse)
}
