package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetAssetInputInfoResponse(
    public val data: List<InputInfo>,
)
