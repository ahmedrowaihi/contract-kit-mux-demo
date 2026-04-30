package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class AskQuestionsJobOutputs(
    public val answers: List<AskQuestionsJobOutputs_Answers>,
)
