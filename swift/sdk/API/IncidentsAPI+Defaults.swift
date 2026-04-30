import Foundation

public extension IncidentsAPI {
    /// GET /data/v1/incidents
    func listIncidents(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListIncidents_Param_OrderBy? = nil,
        orderDirection: ListIncidents_Param_OrderDirection? = nil,
        status: ListIncidents_Param_Status? = nil,
        severity: ListIncidents_Param_Severity? = nil
    ) async throws -> ListIncidentsResponse {
        return try await self.listIncidents(limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, status: status, severity: severity, options: RequestOptions())
    }

    /// GET /data/v1/incidents
    func listIncidentsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListIncidents_Param_OrderBy? = nil,
        orderDirection: ListIncidents_Param_OrderDirection? = nil,
        status: ListIncidents_Param_Status? = nil,
        severity: ListIncidents_Param_Severity? = nil
    ) async throws -> (ListIncidentsResponse, HTTPURLResponse) {
        return try await self.listIncidentsWithResponse(limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, status: status, severity: severity, options: RequestOptions())
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}
    func getIncident(
        INCIDENTID: String
    ) async throws -> IncidentResponse {
        return try await self.getIncident(INCIDENTID: INCIDENTID, options: RequestOptions())
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}
    func getIncidentWithResponse(
        INCIDENTID: String
    ) async throws -> (IncidentResponse, HTTPURLResponse) {
        return try await self.getIncidentWithResponse(INCIDENTID: INCIDENTID, options: RequestOptions())
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    func listRelatedIncidents(
        INCIDENTID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListRelatedIncidents_Param_OrderBy? = nil,
        orderDirection: ListRelatedIncidents_Param_OrderDirection? = nil
    ) async throws -> ListRelatedIncidentsResponse {
        return try await self.listRelatedIncidents(INCIDENTID: INCIDENTID, limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    func listRelatedIncidentsWithResponse(
        INCIDENTID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListRelatedIncidents_Param_OrderBy? = nil,
        orderDirection: ListRelatedIncidents_Param_OrderDirection? = nil
    ) async throws -> (ListRelatedIncidentsResponse, HTTPURLResponse) {
        return try await self.listRelatedIncidentsWithResponse(INCIDENTID: INCIDENTID, limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }
}
