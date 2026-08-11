package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindScenesJobParameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("min_scenes") public val minScenes: Int? = null,
    @SerialName("min_scene_duration_ms") public val minSceneDurationMs: Int? = null,
    @SerialName("output_steering") public val outputSteering: FindScenesOutputSteering? = null,
)
