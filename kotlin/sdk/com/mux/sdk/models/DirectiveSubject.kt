package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveSubject(
    public val type: DirectiveSubject_Type,
)
