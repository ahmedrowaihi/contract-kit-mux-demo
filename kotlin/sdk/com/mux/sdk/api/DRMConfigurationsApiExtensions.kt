package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/drm-configurations */
public suspend fun DRMConfigurationsApi.listDrmConfigurations(
    page: Int?,
    limit: Int?
): ListDRMConfigurationsResponse {
    return this.listDrmConfigurations(page = page, limit = limit, options = RequestOptions())
}

/** GET /video/v1/drm-configurations */
public suspend fun DRMConfigurationsApi.listDrmConfigurationsWithResponse(
    page: Int?,
    limit: Int?
): Pair<ListDRMConfigurationsResponse, Response> {
    return this.listDrmConfigurationsWithResponse(page = page, limit = limit, options = RequestOptions())
}

/** GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID} */
public suspend fun DRMConfigurationsApi.getDrmConfiguration(
    DRMCONFIGURATIONID: String
): DRMConfigurationResponse {
    return this.getDrmConfiguration(DRMCONFIGURATIONID = DRMCONFIGURATIONID, options = RequestOptions())
}

/** GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID} */
public suspend fun DRMConfigurationsApi.getDrmConfigurationWithResponse(
    DRMCONFIGURATIONID: String
): Pair<DRMConfigurationResponse, Response> {
    return this.getDrmConfigurationWithResponse(DRMCONFIGURATIONID = DRMCONFIGURATIONID, options = RequestOptions())
}
