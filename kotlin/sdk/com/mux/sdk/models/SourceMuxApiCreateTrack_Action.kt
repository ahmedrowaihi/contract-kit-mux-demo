package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiCreateTrack_Action(
    public val raw: String,
) {
    @SerialName("create_track") CREATE_TRACK("create_track"),
}
