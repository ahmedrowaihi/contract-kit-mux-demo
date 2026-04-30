package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface AnnotationsApi {
    /** GET /data/v1/annotations */
    suspend fun listAnnotations(
        limit: Int?,
        page: Int?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListAnnotationsResponse

    /** GET /data/v1/annotations */
    suspend fun listAnnotationsWithResponse(
        limit: Int?,
        page: Int?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListAnnotationsResponse, Response>

    /** POST /data/v1/annotations */
    suspend fun createAnnotation(
        body: AnnotationInput,
        options: RequestOptions
    ): AnnotationResponse

    /** POST /data/v1/annotations */
    suspend fun createAnnotationWithResponse(
        body: AnnotationInput,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response>

    /** GET /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun getAnnotation(
        ANNOTATIONID: String,
        options: RequestOptions
    ): AnnotationResponse

    /** GET /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun getAnnotationWithResponse(
        ANNOTATIONID: String,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response>

    /** DELETE /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun deleteAnnotation(
        ANNOTATIONID: String,
        options: RequestOptions
    )

    /** DELETE /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun deleteAnnotationWithResponse(
        ANNOTATIONID: String,
        options: RequestOptions
    ): Response

    /** PATCH /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun updateAnnotation(
        ANNOTATIONID: String,
        body: AnnotationInput,
        options: RequestOptions
    ): AnnotationResponse

    /** PATCH /data/v1/annotations/{ANNOTATION_ID} */
    suspend fun updateAnnotationWithResponse(
        ANNOTATIONID: String,
        body: AnnotationInput,
        options: RequestOptions
    ): Pair<AnnotationResponse, Response>
}
