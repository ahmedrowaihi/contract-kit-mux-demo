package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveResponse(
    public val data: Directive,
)
