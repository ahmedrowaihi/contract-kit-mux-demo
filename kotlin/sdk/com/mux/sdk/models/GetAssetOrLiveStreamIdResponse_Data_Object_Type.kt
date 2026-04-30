package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetAssetOrLiveStreamIdResponse_Data_Object_Type(
    public val raw: String,
) {
    @SerialName("asset") ASSET("asset"),
    @SerialName("live_stream") LIVE_STREAM("live_stream"),
}
