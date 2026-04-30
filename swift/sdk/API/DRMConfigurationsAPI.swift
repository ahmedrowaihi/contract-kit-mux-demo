import Foundation

public protocol DRMConfigurationsAPI {
    /// GET /video/v1/drm-configurations
    func listDrmConfigurations(
        page: Int32?,
        limit: Int32?,
        options: RequestOptions
    ) async throws -> ListDRMConfigurationsResponse

    /// GET /video/v1/drm-configurations
    func listDrmConfigurationsWithResponse(
        page: Int32?,
        limit: Int32?,
        options: RequestOptions
    ) async throws -> (ListDRMConfigurationsResponse, HTTPURLResponse)

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    func getDrmConfiguration(
        DRMCONFIGURATIONID: String,
        options: RequestOptions
    ) async throws -> DRMConfigurationResponse

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    func getDrmConfigurationWithResponse(
        DRMCONFIGURATIONID: String,
        options: RequestOptions
    ) async throws -> (DRMConfigurationResponse, HTTPURLResponse)
}
