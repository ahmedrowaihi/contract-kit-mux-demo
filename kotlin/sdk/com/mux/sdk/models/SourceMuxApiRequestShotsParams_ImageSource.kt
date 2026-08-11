package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiRequestShotsParams_ImageSource(
    public val raw: String,
) {
    @SerialName("create_storyboards") CREATE_STORYBOARDS("create_storyboards"),
    @SerialName("use_shot_midpoint") USE_SHOT_MIDPOINT("use_shot_midpoint"),
}
