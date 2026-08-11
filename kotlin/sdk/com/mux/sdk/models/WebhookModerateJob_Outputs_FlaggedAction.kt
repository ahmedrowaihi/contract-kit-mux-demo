package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Outputs_FlaggedAction(
    public val action: WebhookModerateJob_Outputs_FlaggedAction_Action,
    @SerialName("deleted_playback_ids") public val deletedPlaybackIds: List<String>,
)
