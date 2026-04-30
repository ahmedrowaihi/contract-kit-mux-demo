package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateAssetMasterAccessRequest(
    @SerialName("master_access") public val masterAccess: UpdateAssetMasterAccessRequest_MasterAccess,
)
