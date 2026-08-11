package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiGenerateSubtitles(
    public val via: SourceMuxApiGenerateSubtitles_Via,
    public val action: SourceMuxApiGenerateSubtitles_Action,
    public val params: SourceMuxApiGenerateSubtitlesParams? = null,
)
