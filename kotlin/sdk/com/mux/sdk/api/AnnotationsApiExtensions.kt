package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/annotations */
public suspend fun AnnotationsApi.listAnnotations(
    limit: Int?,
    page: Int?,
    orderDirection: ListAnnotations_Param_OrderDirection?,
    timeframe]: List<String>?
): ListAnnotationsResponse {
    return this.listAnnotations(limit = limit, page = page, orderDirection = orderDirection, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/annotations */
public suspend fun AnnotationsApi.listAnnotationsWithResponse(
    limit: Int?,
    page: Int?,
    orderDirection: ListAnnotations_Param_OrderDirection?,
    timeframe]: List<String>?
): Pair<ListAnnotationsResponse, Response> {
    return this.listAnnotationsWithResponse(limit = limit, page = page, orderDirection = orderDirection, timeframe] = timeframe], options = RequestOptions())
}

/** POST /data/v1/annotations */
public suspend fun AnnotationsApi.createAnnotation(
    body: AnnotationInput
): AnnotationResponse {
    return this.createAnnotation(body = body, options = RequestOptions())
}

/** POST /data/v1/annotations */
public suspend fun AnnotationsApi.createAnnotationWithResponse(
    body: AnnotationInput
): Pair<AnnotationResponse, Response> {
    return this.createAnnotationWithResponse(body = body, options = RequestOptions())
}

/** GET /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.getAnnotation(
    ANNOTATIONID: String
): AnnotationResponse {
    return this.getAnnotation(ANNOTATIONID = ANNOTATIONID, options = RequestOptions())
}

/** GET /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.getAnnotationWithResponse(
    ANNOTATIONID: String
): Pair<AnnotationResponse, Response> {
    return this.getAnnotationWithResponse(ANNOTATIONID = ANNOTATIONID, options = RequestOptions())
}

/** DELETE /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.deleteAnnotation(
    ANNOTATIONID: String
) {
    this.deleteAnnotation(ANNOTATIONID = ANNOTATIONID, options = RequestOptions())
}

/** DELETE /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.deleteAnnotationWithResponse(
    ANNOTATIONID: String
): Response {
    return this.deleteAnnotationWithResponse(ANNOTATIONID = ANNOTATIONID, options = RequestOptions())
}

/** PATCH /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.updateAnnotation(
    ANNOTATIONID: String,
    body: AnnotationInput
): AnnotationResponse {
    return this.updateAnnotation(ANNOTATIONID = ANNOTATIONID, body = body, options = RequestOptions())
}

/** PATCH /data/v1/annotations/{ANNOTATION_ID} */
public suspend fun AnnotationsApi.updateAnnotationWithResponse(
    ANNOTATIONID: String,
    body: AnnotationInput
): Pair<AnnotationResponse, Response> {
    return this.updateAnnotationWithResponse(ANNOTATIONID = ANNOTATIONID, body = body, options = RequestOptions())
}
