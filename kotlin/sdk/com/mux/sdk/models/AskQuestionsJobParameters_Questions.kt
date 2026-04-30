package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AskQuestionsJobParameters_Questions(
    public val question: String,
    @SerialName("answer_options") public val answerOptions: List<String>? = null,
)
