package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Parameters_OnFlagged(
    public val action: WebhookModerateJob_Parameters_OnFlagged_Action,
)
