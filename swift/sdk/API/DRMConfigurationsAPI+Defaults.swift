import Foundation

public extension DRMConfigurationsAPI {
    /// GET /video/v1/drm-configurations
    func listDrmConfigurations(
        page: Int32? = nil,
        limit: Int32? = nil
    ) async throws -> ListDRMConfigurationsResponse {
        return try await self.listDrmConfigurations(page: page, limit: limit, options: RequestOptions())
    }

    /// GET /video/v1/drm-configurations
    func listDrmConfigurationsWithResponse(
        page: Int32? = nil,
        limit: Int32? = nil
    ) async throws -> (ListDRMConfigurationsResponse, HTTPURLResponse) {
        return try await self.listDrmConfigurationsWithResponse(page: page, limit: limit, options: RequestOptions())
    }

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    func getDrmConfiguration(
        DRMCONFIGURATIONID: String
    ) async throws -> DRMConfigurationResponse {
        return try await self.getDrmConfiguration(DRMCONFIGURATIONID: DRMCONFIGURATIONID, options: RequestOptions())
    }

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    func getDrmConfigurationWithResponse(
        DRMCONFIGURATIONID: String
    ) async throws -> (DRMConfigurationResponse, HTTPURLResponse) {
        return try await self.getDrmConfigurationWithResponse(DRMCONFIGURATIONID: DRMCONFIGURATIONID, options: RequestOptions())
    }
}
