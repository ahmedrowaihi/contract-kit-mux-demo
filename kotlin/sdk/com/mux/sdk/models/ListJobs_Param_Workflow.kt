package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class ListJobs_Param_Workflow(
    public val raw: String,
) {
    @SerialName("summarize") SUMMARIZE("summarize"),
    @SerialName("moderate") MODERATE("moderate"),
    @SerialName("generate-chapters") GENERATE_CHAPTERS("generate-chapters"),
    @SerialName("translate-captions") TRANSLATE_CAPTIONS("translate-captions"),
    @SerialName("ask-questions") ASK_QUESTIONS("ask-questions"),
    @SerialName("find-key-moments") FIND_KEY_MOMENTS("find-key-moments"),
}
