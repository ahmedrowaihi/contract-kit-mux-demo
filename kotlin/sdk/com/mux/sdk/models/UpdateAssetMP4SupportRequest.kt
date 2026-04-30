package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateAssetMP4SupportRequest(
    @SerialName("mp4_support") public val mp4Support: UpdateAssetMP4SupportRequest_Mp4Support,
)
