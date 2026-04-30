package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetAssetOrLiveStreamIdResponse_Data_Object(
    public val id: String,
    public val type: GetAssetOrLiveStreamIdResponse_Data_Object_Type,
)
