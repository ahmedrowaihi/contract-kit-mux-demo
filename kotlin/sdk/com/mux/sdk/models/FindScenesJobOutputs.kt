package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class FindScenesJobOutputs(
    public val scenes: List<FindScenesJobOutputs_Scenes>,
)
