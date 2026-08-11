package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ModerateJobOutputs_FlaggedAction(
    public val action: ModerateJobOutputs_FlaggedAction_Action,
    @SerialName("deleted_playback_ids") public val deletedPlaybackIds: List<String>,
)
