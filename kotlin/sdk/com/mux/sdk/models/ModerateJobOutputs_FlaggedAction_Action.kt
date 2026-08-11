package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class ModerateJobOutputs_FlaggedAction_Action(
    public val raw: String,
) {
    @SerialName("delete_playback_ids") DELETE_PLAYBACK_IDS("delete_playback_ids"),
}
