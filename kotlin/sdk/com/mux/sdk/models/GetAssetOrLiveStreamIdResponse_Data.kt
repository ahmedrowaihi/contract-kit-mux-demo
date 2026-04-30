package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetAssetOrLiveStreamIdResponse_Data(
    public val id: String,
    public val policy: PlaybackPolicy,
    public val `object`: GetAssetOrLiveStreamIdResponse_Data_Object,
)
