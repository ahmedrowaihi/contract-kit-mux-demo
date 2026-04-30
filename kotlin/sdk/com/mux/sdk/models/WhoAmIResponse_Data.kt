package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WhoAmIResponse_Data(
    public val permissions: List<String>,
    @SerialName("organization_name") public val organizationName: String,
    @SerialName("organization_id") public val organizationId: String,
    @SerialName("environment_type") public val environmentType: String,
    @SerialName("environment_name") public val environmentName: String,
    @SerialName("environment_id") public val environmentId: String,
    @SerialName("access_token_name") public val accessTokenName: String,
)
