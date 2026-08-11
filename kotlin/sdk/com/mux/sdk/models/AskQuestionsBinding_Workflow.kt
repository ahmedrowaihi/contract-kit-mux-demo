package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class AskQuestionsBinding_Workflow(
    public val raw: String,
) {
    @SerialName("ask-questions") ASK_QUESTIONS("ask-questions"),
}
