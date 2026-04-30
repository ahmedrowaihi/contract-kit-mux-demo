package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateLiveStreamNewAssetSettings(
    @SerialName("mp4_support") public val mp4Support: UpdateLiveStreamNewAssetSettings_Mp4Support? = null,
    @SerialName("master_access") public val masterAccess: UpdateLiveStreamNewAssetSettings_MasterAccess? = null,
    @SerialName("video_quality") public val videoQuality: UpdateLiveStreamNewAssetSettings_VideoQuality? = null,
    public val meta: AssetMetadata? = null,
)
