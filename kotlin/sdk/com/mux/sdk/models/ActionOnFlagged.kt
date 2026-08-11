package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ActionOnFlagged(
    public val action: ActionOnFlagged_Action,
)
