import Foundation

public protocol AnnotationsAPI {
    /// GET /data/v1/annotations
    func listAnnotations(
        limit: Int32?,
        page: Int32?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListAnnotationsResponse

    /// GET /data/v1/annotations
    func listAnnotationsWithResponse(
        limit: Int32?,
        page: Int32?,
        orderDirection: ListAnnotations_Param_OrderDirection?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListAnnotationsResponse, HTTPURLResponse)

    /// POST /data/v1/annotations
    func createAnnotation(
        body: AnnotationInput,
        options: RequestOptions
    ) async throws -> AnnotationResponse

    /// POST /data/v1/annotations
    func createAnnotationWithResponse(
        body: AnnotationInput,
        options: RequestOptions
    ) async throws -> (AnnotationResponse, HTTPURLResponse)

    /// GET /data/v1/annotations/{ANNOTATION_ID}
    func getAnnotation(
        ANNOTATIONID: UUID,
        options: RequestOptions
    ) async throws -> AnnotationResponse

    /// GET /data/v1/annotations/{ANNOTATION_ID}
    func getAnnotationWithResponse(
        ANNOTATIONID: UUID,
        options: RequestOptions
    ) async throws -> (AnnotationResponse, HTTPURLResponse)

    /// DELETE /data/v1/annotations/{ANNOTATION_ID}
    func deleteAnnotation(
        ANNOTATIONID: UUID,
        options: RequestOptions
    ) async throws

    /// DELETE /data/v1/annotations/{ANNOTATION_ID}
    func deleteAnnotationWithResponse(
        ANNOTATIONID: UUID,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PATCH /data/v1/annotations/{ANNOTATION_ID}
    func updateAnnotation(
        ANNOTATIONID: UUID,
        body: AnnotationInput,
        options: RequestOptions
    ) async throws -> AnnotationResponse

    /// PATCH /data/v1/annotations/{ANNOTATION_ID}
    func updateAnnotationWithResponse(
        ANNOTATIONID: UUID,
        body: AnnotationInput,
        options: RequestOptions
    ) async throws -> (AnnotationResponse, HTTPURLResponse)
}
