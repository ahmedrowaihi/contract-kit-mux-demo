package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface DRMConfigurationsApi {
    /** GET /video/v1/drm-configurations */
    suspend fun listDrmConfigurations(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): ListDRMConfigurationsResponse

    /** GET /video/v1/drm-configurations */
    suspend fun listDrmConfigurationsWithResponse(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): Pair<ListDRMConfigurationsResponse, Response>

    /** GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID} */
    suspend fun getDrmConfiguration(
        DRMCONFIGURATIONID: String,
        options: RequestOptions
    ): DRMConfigurationResponse

    /** GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID} */
    suspend fun getDrmConfigurationWithResponse(
        DRMCONFIGURATIONID: String,
        options: RequestOptions
    ): Pair<DRMConfigurationResponse, Response>
}
