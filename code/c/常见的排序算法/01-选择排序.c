#include <stdio.h>

void myswap(int arr[], int minIndex, int i)
{
    int tmp = arr[minIndex];
    arr[minIndex] = arr[i];
    arr[i] = tmp;
}

void sortFunc(int arr[], int n)
{
    int minIndex;
    for (int i = 0; i < n - 1; i++)
    {
        // 首先默认当前i索引处的元素是最小的
        minIndex = i;
        for (int j = i + 1; j < n; j++)
        {
            // 如果当前j索引上的元素要比arr[minIndex]的元素小，则把j索引值赋值给minIndex，j的for循环结束后，然后执行swap函数
            if (arr[j] < arr[minIndex])
            {
                minIndex = j;
            }
        }
        myswap(arr, minIndex, i);
    }
}

void print(int arr[], int n)
{
    for (int i = 0; i < n; i++)
    {
        printf("%d ", arr[i]);
    }
    printf("\n");
}

int main()
{
    int arr[] = {12, 23, 434, 11, 4, 53, 65, 0, 12, -12, 25};
    int n = sizeof(arr) / sizeof(arr[0]); /* 元素个数 = 总字节数 / 单个元素的字节数 */
    printf("排序前的数组：\n");
    print(arr, n);
    printf("排序后的数组：\n");
    sortFunc(arr, n);
    print(arr, n);
    return 0;
}