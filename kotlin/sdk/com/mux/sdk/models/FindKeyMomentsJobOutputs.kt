package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsJobOutputs(
    public val moments: List<FindKeyMomentsJobOutputs_Moments>,
)
