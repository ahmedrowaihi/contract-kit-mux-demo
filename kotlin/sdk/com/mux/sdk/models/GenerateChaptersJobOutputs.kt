package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GenerateChaptersJobOutputs(
    public val chapters: List<GenerateChaptersJobOutputs_Chapters>,
)
